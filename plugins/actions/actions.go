// Package actions performs one Action on a page.
//
// It is the second half of the surface: the snapshot says what can be done, this
// does it. Every method resolves its selector through the tab's own action path,
// which is what gives retries and actionability checks for free — a click on a
// control that is still animating into place waits for it rather than missing.
//
// There is no handle registry here either. An Action carries its own XPath, so
// an action that was observed ten minutes ago still runs if the page still has
// that element.
package actions

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"openwebhands/contracts"
	"openwebhands/kernel"
)

// Runner executes Actions.
type Runner struct{}

// New returns the runner. It holds no state.
func New() *Runner { return &Runner{} }

func (r *Runner) Name() string { return "actions" }

func (r *Runner) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "actions",
		Version:  "1.0.0",
		Language: "go",
		Entry:    "Runner",
		Provides: []string{"click", "fill", "type", "select", "press", "hover", "drag", "check", "upload", "scroll", "goto", "eval"},
	}
}

func (r *Runner) Init(ctx context.Context, deps kernel.Dependencies) error { return nil }
func (r *Runner) Start(ctx context.Context) error                          { return nil }
func (r *Runner) Stop(ctx context.Context) error                           { return nil }

// Run implements contracts.Runner.
func (r *Runner) Run(ctx context.Context, tab contracts.Tab, a contracts.Action) (string, error) {
	if tab == nil {
		return "", fmt.Errorf("no tab to act on")
	}
	method := strings.ToLower(strings.TrimSpace(a.Method))
	if method == "" {
		method = "click"
	}
	arg := func(i int) string {
		if i < len(a.Arguments) {
			return a.Arguments[i]
		}
		return ""
	}
	what := a.Description
	if what == "" {
		what = a.Selector
	}

	switch method {
	case "click":
		if err := tab.Act(ctx, a.Selector, func(el contracts.Actable) error { return el.Click(ctx) }); err != nil {
			return "", fmt.Errorf("click %s: %w", what, err)
		}
		return "clicked " + what, nil

	case "fill", "type":
		text := arg(0)
		if err := tab.Act(ctx, a.Selector, func(el contracts.Actable) error { return el.Input(ctx, text) }); err != nil {
			return "", fmt.Errorf("%s %s: %w", method, what, err)
		}
		return fmt.Sprintf("%s %q into %s", pastTense(method), text, what), nil

	case "select":
		if len(a.Arguments) == 0 {
			return "", fmt.Errorf("select %s: an option value is required", what)
		}
		if err := tab.Act(ctx, a.Selector, func(el contracts.Actable) error {
			return el.Select(ctx, a.Arguments, contracts.SelectorText)
		}); err != nil {
			return "", fmt.Errorf("select %s: %w", what, err)
		}
		return fmt.Sprintf("selected %q in %s", strings.Join(a.Arguments, ", "), what), nil

	case "press":
		key := arg(0)
		if key == "" {
			return "", fmt.Errorf("press: a key is required")
		}
		if err := tab.Keys(ctx, key); err != nil {
			return "", fmt.Errorf("press %s: %w", key, err)
		}
		return "pressed " + key, nil

	case "hover":
		if err := tab.Act(ctx, a.Selector, func(el contracts.Actable) error { return tab.Hover(ctx, el) }); err != nil {
			return "", fmt.Errorf("hover %s: %w", what, err)
		}
		return "hovered " + what, nil

	case "drag":
		dx, _ := strconv.ParseFloat(arg(0), 64)
		dy, _ := strconv.ParseFloat(arg(1), 64)
		if err := tab.Act(ctx, a.Selector, func(el contracts.Actable) error { return tab.Drag(ctx, el, dx, dy) }); err != nil {
			return "", fmt.Errorf("drag %s: %w", what, err)
		}
		return fmt.Sprintf("dragged %s by %.0f,%.0f", what, dx, dy), nil

	case "check":
		want := true
		if v := strings.ToLower(arg(0)); v == "false" || v == "uncheck" {
			want = false
		}
		changed := false
		if err := tab.Act(ctx, a.Selector, func(el contracts.Actable) error {
			checked, err := el.Checked(ctx)
			if err != nil {
				return err
			}
			if checked == want {
				return nil
			}
			changed = true
			return el.Click(ctx)
		}); err != nil {
			return "", fmt.Errorf("check %s: %w", what, err)
		}
		if !changed {
			return "left " + what + " as it was", nil
		}
		return "checked " + what, nil

	case "upload":
		if len(a.Arguments) == 0 {
			return "", fmt.Errorf("upload %s: a file path is required", what)
		}
		if err := tab.Act(ctx, a.Selector, func(el contracts.Actable) error {
			return el.SetFiles(ctx, a.Arguments)
		}); err != nil {
			return "", fmt.Errorf("upload %s: %w", what, err)
		}
		return fmt.Sprintf("uploaded %s to %s", strings.Join(a.Arguments, ", "), what), nil

	case "scroll":
		dx, _ := strconv.ParseFloat(arg(0), 64)
		dy, _ := strconv.ParseFloat(arg(1), 64)
		if dx == 0 && dy == 0 {
			dy = 600
		}
		if err := tab.Scroll(ctx, dx, dy); err != nil {
			return "", fmt.Errorf("scroll: %w", err)
		}
		return fmt.Sprintf("scrolled %.0f,%.0f", dx, dy), nil

	case "goto", "navigate":
		url := arg(0)
		if url == "" && strings.HasPrefix(a.Selector, "http") {
			url = a.Selector
		}
		if url == "" {
			return "", fmt.Errorf("goto: a URL is required")
		}
		if err := tab.Navigate(ctx, url); err != nil {
			return "", fmt.Errorf("goto %s: %w", url, err)
		}
		return "navigated to " + url, nil

	case "eval", "evaluate":
		js := arg(0)
		if js == "" {
			js = a.Selector
		}
		out, err := tab.Eval(ctx, js)
		if err != nil {
			return "", fmt.Errorf("evaluate: %w", err)
		}
		if len(out) > 200 {
			out = out[:200] + "…"
		}
		return out, nil
	}

	return "", fmt.Errorf("unsupported method %q (try click, fill, type, select, press, hover, drag, check, upload, scroll, goto or eval)", method)
}

// pastTense is the verb as a person would say it afterwards. "filld" is what
// string concatenation gets you, and a message an agent quotes back to a user is
// worth getting right.
func pastTense(verb string) string {
	switch verb {
	case "click", "send_click":
		return "clicked"
	case "fill":
		return "filled"
	case "type":
		return "typed"
	case "select":
		return "selected"
	case "press":
		return "pressed"
	case "hover":
		return "hovered"
	case "check":
		return "checked"
	case "uncheck":
		return "unchecked"
	case "upload":
		return "uploaded"
	case "scroll":
		return "scrolled"
	case "drag":
		return "dragged"
	case "goto", "navigate":
		return "navigated to"
	case "eval":
		return "evaluated"
	case "":
		return "acted on"
	}
	return verb + "ed"
}
