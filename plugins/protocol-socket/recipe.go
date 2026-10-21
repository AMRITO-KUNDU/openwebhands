package socket

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Step is one command in a recipe. `assert` steps act as pass/fail gates.
type Step struct {
	Op   string         `json:"op"`
	Args map[string]any `json:"args,omitempty"`
	Note string         `json:"note,omitempty"`
}

// Recipe is a named, replayable sequence of commands — a workflow you can run
// again and again, and score.
type Recipe struct {
	Name  string `json:"name"`
	Steps []Step `json:"steps"`
}

// StepResult is the outcome of one step.
type StepResult struct {
	Index int
	Op    string
	OK    bool
	Text  string
	Err   string
}

// Report is the outcome of running a recipe.
type Report struct {
	Name    string
	Results []StepResult
	Passed  int
	Total   int
	OK      bool
}

// LoadRecipe reads a recipe from a JSON file.
func LoadRecipe(path string) (Recipe, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Recipe{}, err
	}
	var r Recipe
	if err := json.Unmarshal(data, &r); err != nil {
		return Recipe{}, fmt.Errorf("parsing %s: %w", path, err)
	}
	if r.Name == "" {
		r.Name = filepath.Base(path)
	}
	return r, nil
}

// RunRecipe runs every step against the daemon and reports the outcome.
func RunRecipe(c *Client, r Recipe) Report {
	rep := Report{Name: r.Name, Total: len(r.Steps)}
	for i, s := range r.Steps {
		resp, err := c.Send(Request{Op: s.Op, Args: s.Args})
		sr := StepResult{Index: i + 1, Op: s.Op}
		if err != nil {
			sr.Err = err.Error()
		} else {
			sr.OK = resp.OK
			sr.Text = resp.Text
			sr.Err = resp.Err
		}
		if sr.OK {
			rep.Passed++
		}
		rep.Results = append(rep.Results, sr)
	}
	rep.OK = rep.Total > 0 && rep.Passed == rep.Total
	return rep
}

// BenchReport is the outcome of a directory of recipes.
type BenchReport struct {
	Recipes []Report
	Passed  int
	Total   int
}

// BenchDir runs every *.json recipe in dir and scores them.
func BenchDir(c *Client, dir string) (BenchReport, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return BenchReport{}, err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(files)

	var out BenchReport
	for _, f := range files {
		r, err := LoadRecipe(f)
		if err != nil {
			out.Recipes = append(out.Recipes, Report{Name: filepath.Base(f), Total: 0})
			continue
		}
		rep := RunRecipe(c, r)
		out.Recipes = append(out.Recipes, rep)
		out.Total++
		if rep.OK {
			out.Passed++
		}
	}
	return out, nil
}

// FormatReport renders a recipe report for the terminal.
func FormatReport(rep Report) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "recipe: %s\n", rep.Name)
	for _, r := range rep.Results {
		status := "ok"
		if !r.OK {
			status = "FAIL"
		}
		line := fmt.Sprintf("  [%d/%d] %-9s %s", r.Index, rep.Total, r.Op, status)
		if r.Err != "" {
			line += "  " + r.Err
		} else if r.Text != "" && len(r.Text) < 80 {
			line += "  " + strings.ReplaceAll(r.Text, "\n", " ")
		}
		sb.WriteString(line + "\n")
	}
	verdict := "PASS"
	if !rep.OK {
		verdict = "FAIL"
	}
	fmt.Fprintf(&sb, "  => %s  %d/%d steps\n", verdict, rep.Passed, rep.Total)
	return sb.String()
}
