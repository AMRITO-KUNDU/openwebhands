package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"openwebhands/contracts"
)

type recordedElement struct {
	Handle       string   `json:"handle,omitempty"`
	Role         string   `json:"role"`
	Name         string   `json:"name,omitempty"`
	State        []string `json:"state,omitempty"`
	Depth        int      `json:"depth"`
	ValuePresent bool     `json:"value_present,omitempty"`
}

type recordedPage struct {
	URL     string            `json:"url,omitempty"`
	Title   string            `json:"title,omitempty"`
	Targets []recordedElement `json:"targets"`
}

type recordedChange struct {
	Element recordedElement `json:"element"`
	Fields  []string        `json:"fields"`
}

type recordedDiff struct {
	FromURL      string            `json:"from_url,omitempty"`
	ToURL        string            `json:"to_url,omitempty"`
	TitleChanged bool              `json:"title_changed,omitempty"`
	Added        []recordedElement `json:"added"`
	Removed      []recordedElement `json:"removed"`
	Changed      []recordedChange  `json:"changed"`
}

type recordedAction struct {
	Index         int    `json:"index"`
	Action        string `json:"action"`
	Target        string `json:"target,omitempty"`
	ValueProvided bool   `json:"value_provided,omitempty"`
}

type recordedResult struct {
	Index  int    `json:"index"`
	Action string `json:"action"`
	OK     bool   `json:"ok"`
}

type recordedCheck struct {
	Status string `json:"status"`
}

type runRecord struct {
	Version       int              `json:"version"`
	RunID         string           `json:"run_id"`
	StartedAt     string           `json:"started_at"`
	FinishedAt    string           `json:"finished_at"`
	Status        string           `json:"status"`
	Before        recordedPage     `json:"before"`
	Actions       []recordedAction `json:"actions"`
	ActionResults []recordedResult `json:"action_results"`
	ActionError   bool             `json:"action_error,omitempty"`
	After         recordedPage     `json:"after"`
	AfterError    bool             `json:"after_error,omitempty"`
	Diff          recordedDiff     `json:"diff"`
	Check         recordedCheck    `json:"check"`
	CheckError    bool             `json:"check_error,omitempty"`
	DigestSHA256  string           `json:"digest_sha256,omitempty"`
}

func (p *MCPProtocol) addRunRecordTool(addTool func(*mcpsdk.Tool, mcpsdk.ToolHandler)) {
	t := &mcpsdk.Tool{
		Name:        "browser_run_record",
		Description: "Run only the explicit steps you provide and check only the condition you provide. Returns an inline, versioned record with before-state, actions, after-state diff, and PASS/FAIL. Input values, scripts, condition text, URL query strings, and URL fragments are not stored; the record is not persisted automatically.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"steps": map[string]any{
					"type": "array", "minItems": 1, "maxItems": 50,
					"description": "Caller-chosen actions in order; no planning or follow-up actions are performed.",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"action": map[string]any{"type": "string", "enum": []string{"click", "fill", "select", "check", "uncheck", "navigate", "submit", "upload", "eval", "wait"}},
							"target": map[string]any{"type": "string"},
							"value":  map[string]any{"type": "string"},
						},
						"required": []string{"action"},
					},
				},
				"condition": map[string]any{"type": "string", "description": "Caller-supplied JavaScript condition expected to be truthy; its source is not stored."},
			},
			"required": []string{"steps", "condition"},
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"version":        map[string]any{"type": "integer"},
				"run_id":         map[string]any{"type": "string"},
				"status":         map[string]any{"type": "string", "enum": []string{"PASS", "FAIL"}},
				"before":         map[string]any{"type": "object"},
				"actions":        map[string]any{"type": "array"},
				"action_results": map[string]any{"type": "array"},
				"after":          map[string]any{"type": "object"},
				"diff":           map[string]any{"type": "object"},
				"check":          map[string]any{"type": "object"},
				"digest_sha256":  map[string]any{"type": "string"},
			},
			"required": []string{"version", "run_id", "status", "before", "actions", "action_results", "after", "diff", "check", "digest_sha256"},
		},
	}
	addTool(t, func(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
		steps, err := stepsOf(req)
		if err != nil {
			return nil, err
		}
		if len(steps) == 0 || len(steps) > 50 {
			return nil, fmt.Errorf("steps must contain between 1 and 50 actions")
		}
		condition := strings.TrimSpace(argStr(req, "condition"))
		if condition == "" {
			return nil, fmt.Errorf("condition is required")
		}
		ws := p.wsFor(ctx)
		if ws == nil || ws.Tab() == nil || ws.Mapper() == nil || ws.Dispatcher() == nil {
			return nil, fmt.Errorf("browser workspace is unavailable")
		}
		started := time.Now().UTC()
		before, err := ws.Mapper().Look(ctx, ws.Tab())
		if err != nil {
			return nil, fmt.Errorf("read page before run: %w", err)
		}
		results, actionErr := ws.Dispatcher().Act(ctx, ws.Tab(), steps)
		checkResult, checkErr := ws.Dispatcher().Assert(ctx, ws.Tab(), condition)
		after, afterErr := ws.Mapper().Look(ctx, ws.Tab())
		if afterErr != nil {
			after = before
		}
		checkStatus := "ERROR"
		if checkErr == nil {
			checkStatus = "FAIL"
			if checkResult.OK {
				checkStatus = "PASS"
			}
		}
		record := makeRunRecord(before, after, steps, results, actionErr != nil, afterErr != nil, checkStatus, checkErr != nil, started)
		record, err = sealRunRecord(record)
		if err != nil {
			return nil, fmt.Errorf("seal run record: %w", err)
		}
		payload, err := json.MarshalIndent(record, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("encode run record: %w", err)
		}
		var structured map[string]any
		if err := json.Unmarshal(payload, &structured); err != nil {
			return nil, fmt.Errorf("prepare structured run record: %w", err)
		}
		return &mcpsdk.CallToolResult{
			Content:           []mcpsdk.Content{&mcpsdk.TextContent{Text: string(payload)}},
			StructuredContent: structured,
		}, nil
	})
}

func safeRecordURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	u.User = nil
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	u.RawFragment = ""
	return u.String()
}

func recordedPageFromView(view contracts.PageView) recordedPage {
	page := recordedPage{URL: safeRecordURL(view.URL), Title: view.Title, Targets: make([]recordedElement, 0, len(view.Targets))}
	for _, element := range view.Targets {
		page.Targets = append(page.Targets, recordedElement{
			Handle:       element.Handle,
			Role:         element.Role,
			Name:         element.Name,
			State:        append([]string(nil), element.State...),
			Depth:        element.Depth,
			ValuePresent: element.Value != "",
		})
	}
	return page
}

func elementKey(e contracts.Element) string {
	if e.Handle != "" {
		return "handle:" + e.Handle
	}
	return fmt.Sprintf("node:%s\x00%s\x00%d", e.Role, e.Name, e.Depth)
}

func recordedElementFrom(element contracts.Element) recordedElement {
	return recordedPageFromView(contracts.PageView{Targets: []contracts.Element{element}}).Targets[0]
}

func recordedPageDiff(before, after contracts.PageView) recordedDiff {
	diff := recordedDiff{
		FromURL: safeRecordURL(before.URL), ToURL: safeRecordURL(after.URL),
		TitleChanged: before.Title != after.Title,
		Added:        []recordedElement{}, Removed: []recordedElement{}, Changed: []recordedChange{},
	}
	beforeByKey := make(map[string]contracts.Element, len(before.Targets))
	afterByKey := make(map[string]contracts.Element, len(after.Targets))
	for _, element := range before.Targets {
		beforeByKey[elementKey(element)] = element
	}
	for _, element := range after.Targets {
		afterByKey[elementKey(element)] = element
	}
	for _, element := range after.Targets {
		old, ok := beforeByKey[elementKey(element)]
		if !ok {
			diff.Added = append(diff.Added, recordedElementFrom(element))
			continue
		}
		fields := make([]string, 0, 5)
		if old.Name != element.Name {
			fields = append(fields, "name")
		}
		if old.Role != element.Role {
			fields = append(fields, "role")
		}
		if !sameStrings(old.State, element.State) {
			fields = append(fields, "state")
		}
		if old.Value != element.Value {
			fields = append(fields, "value_changed")
		}
		if old.Depth != element.Depth {
			fields = append(fields, "depth")
		}
		if len(fields) != 0 {
			sort.Strings(fields)
			diff.Changed = append(diff.Changed, recordedChange{Element: recordedElementFrom(element), Fields: fields})
		}
	}
	for _, element := range before.Targets {
		if _, ok := afterByKey[elementKey(element)]; !ok {
			diff.Removed = append(diff.Removed, recordedElementFrom(element))
		}
	}
	return diff
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func makeRunRecord(before, after contracts.PageView, steps []contracts.Step, results []contracts.StepResult, actionErr, afterErr bool, checkStatus string, checkErr bool, started time.Time) runRecord {
	finished := time.Now().UTC()
	record := runRecord{
		Version: 1, RunID: fmt.Sprintf("run-%d", started.UnixNano()),
		StartedAt: started.UTC().Format(time.RFC3339Nano), FinishedAt: finished.Format(time.RFC3339Nano),
		Before: recordedPageFromView(before), Actions: make([]recordedAction, 0, len(steps)),
		ActionResults: make([]recordedResult, 0, len(results)), ActionError: actionErr,
		After: recordedPageFromView(after), AfterError: afterErr, Diff: recordedPageDiff(before, after),
		Check: recordedCheck{Status: checkStatus}, CheckError: checkErr,
	}
	for i, step := range steps {
		record.Actions = append(record.Actions, recordedAction{
			Index: i, Action: strings.ToLower(strings.TrimSpace(step.Action)),
			Target: step.Target, ValueProvided: step.Value != "",
		})
	}
	for _, result := range results {
		record.ActionResults = append(record.ActionResults, recordedResult{Index: result.Index, Action: result.Action, OK: result.OK})
	}
	allActionsOK := !actionErr && len(results) == len(steps)
	for _, result := range results {
		if !result.OK {
			allActionsOK = false
		}
	}
	if allActionsOK && checkStatus == "PASS" && !afterErr {
		record.Status = "PASS"
	} else {
		record.Status = "FAIL"
	}
	return record
}

func sealRunRecord(record runRecord) (runRecord, error) {
	record.DigestSHA256 = ""
	payload, err := json.Marshal(record)
	if err != nil {
		return record, err
	}
	digest := sha256.Sum256(payload)
	record.DigestSHA256 = hex.EncodeToString(digest[:])
	return record, nil
}
