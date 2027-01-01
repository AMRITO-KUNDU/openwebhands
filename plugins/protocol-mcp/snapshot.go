package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/AMRITO-KUNDU/openwebhands/sdk"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// The snapshot surface, in Client's own shape.
//
// Their agent-facing tool set is three tools, and the output of the most
// important one is not JSON: it is a printed tree, one line per node, each with a
// bracketed id, and the agent acts by that id. This file produces that text and
// keeps the id → locator map beside it, so the ids mean something when they come
// back.
//
// The error strings are theirs too, word for word, because an agent that learned
// to recover from "call snapshot again" should not have to learn a second
// dialect.

const (
	noHydratedSnapshotError = "No hydrated snapshot exists for the active page; call snapshot first."
	navigatedSnapshotError  = "The active page navigated after its snapshot; call snapshot again."
	staleSnapshotIDTemplate = `Snapshot ID "%s" is stale or not actionable; call snapshot again.`
)

// hydration is what one snapshot left behind for the page it was taken on.
type hydration struct {
	url       string
	xpathByID map[string]string
}

// snapshots keeps the last hydration per page id.
type snapshots struct {
	mu      sync.Mutex
	byPage  map[string]hydration
	history openwebhands.SnapshotHistory
}

func newSnapshots() *snapshots { return &snapshots{byPage: map[string]hydration{}} }

func (s *snapshots) put(pageID string, h hydration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byPage[pageID] = h
}

func (s *snapshots) get(pageID string) (hydration, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.byPage[pageID]
	return h, ok
}

func (s *snapshots) drop(pageID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.byPage, pageID)
	s.history.ResetPrefix(pageID + "|")
}

func snapshotTool() *mcpsdk.Tool {
	return tool("snapshot",
		"Read the page as a compact accessibility tree. Only actionable controls have bracketed IDs. Use run with an ID to interact; inspect again after page changes. State, labels and groups provide context; use screenshot for visual content.",
		map[string]any{
			"format":         prop("string", "tree (default, one line per node), cli (the same drawn with box characters), or markdown (the page as a document, ids kept)."),
			"full":           prop("boolean", "Keep all passive text, as well as all actionable controls."),
			"filter":         prop("string", "Keep lines matching a substring, or a /regexp/, and their ancestor path."),
			"context":        prop("integer", "With filter, positive context retains complete matched semantic items/forms; otherwise keep nearby lines (0-12)."),
			"waitMs":         prop("integer", "With filter, wait for matching content for up to this many milliseconds (0-30000). No action replay."),
			"maxDepth":       prop("integer", "Keep lines at this depth or shallower."),
			"compact":        prop("boolean", "Drop the lines that carry nothing an action can use."),
			"includeIframes": prop("boolean", "Accepted for compatibility; frame controls are already nested under their iframe line."),
		})
}

func runTool() *mcpsdk.Tool {
	return tool("run",
		"Act on the page. Four shapes, easiest first: a sentence ({\"instruction\": \"click the pay now button\"}), one action ({\"op\": \"click\", \"id\": \"0-15\"}), several actions ({\"actions\": [...]}), or a script ({\"code\": \"...\"}) that runs with a Playwright-shaped page in scope. An id-based action returns {completed, url, observation}; completed counts dispatched actions, not verified goals; a sentence returns the same plus action_description; a script returns its own value.",
		map[string]any{
			"observe":         prop("boolean", "Return a fresh hydrated tree or structural diff after an action. Defaults to true in agent mode."),
			"observe_filter":  prop("string", "After the action, wait for matching snapshot content, with nearby context. Never replays the action."),
			"observe_context": prop("integer", "Positive context preserves complete matching items/forms, otherwise nearby lines, 0-12 (default 4)."),
			"observe_wait_ms": prop("integer", "Observation filter wait in milliseconds, 0-30000 (default 10000)."),
			"expect": map[string]any{"type": "object", "description": "Optional explicit visible-text or URL-substring condition; checked without replaying input.", "properties": map[string]any{
				"text":         prop("string", "Expected visible page text."),
				"url_contains": prop("string", "Expected substring of the active URL."),
			}},
			"instruction": prop("string", "A sentence to carry out against the page, e.g. \"fill the email with a@b.com\". Needs no snapshot and no id. Fails with what it could not find when nothing matches."),
			"op":          prop("string", "goto or tab-new (url); tabs, tab-select, tab-close (id for select/close); get-href (snapshot id); read; click, fill, type, select, press, hover, check, uncheck, scroll_to (id, optional value)."),
			"url":         prop("string", "URL for op=goto or tab-new."),
			"format":      prop("string", "For op=read: text (default) or markdown."),
			"main":        prop("boolean", "For op=read: prefer a unique visible main/article landmark."),
			"id":          prop("string", "The bracketed id from the latest snapshot, for a flat action."),
			"value":       prop("string", "The text for fill and type, the key for press, or the option for select, for a flat action."),
			"actions": map[string]any{
				"type":        "array",
				"description": "Actions to run, in order.",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"op":     prop("string", "click, fill, type, select, press, hover, check, uncheck or scroll_to."),
						"id":     prop("string", "The bracketed id from the latest snapshot."),
						"value":  prop("string", "The text for fill and type, or the key for press."),
						"values": map[string]any{"description": "The option or options for select.", "type": []string{"string", "array"}},
					},
					"required": []string{"op", "id"},
				},
			},
			"code": prop("string", "A script body with page, context and browser in scope. Runs inside the page: clicks are DOM events, and page.goto works only as the script's first action. Returns whatever it returns, as JSON. Turn off with allow_code: false."),
		})
}

// handleSnapshot prints the tree and remembers what its ids mean.
func (s *Server) handleSnapshot(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	page, err := s.activePage(ctx)
	if err != nil {
		return nil, err
	}
	options := &openwebhands.PageSnapshotOptions{}
	if v, ok := m["includeIframes"].(bool); ok {
		options.IncludeIframes = &v
	}
	// Nothing cut, when the caller asks for the whole page.
	if v, ok := m["full"].(bool); ok && v {
		options.Full = &v
	}
	format := openwebhands.SnapshotFormatOptions{MaxDepth: -1, Compact: boolean(m, "compact", false), Filter: str(m, "filter")}
	if n, ok := m["context"].(float64); ok {
		if n < 0 || n > 12 || n != float64(int(n)) || format.Filter == "" {
			return nil, fmt.Errorf("context requires a filter and an integer between 0 and 12")
		}
		format.Context = int(n)
	}
	if depth, ok := m["maxDepth"].(float64); ok {
		format.MaxDepth = int(depth)
	}
	waitMS := 0
	if n, ok := m["waitMs"].(float64); ok {
		if n < 0 || n > 30000 || n != float64(int(n)) || format.Filter == "" {
			return nil, fmt.Errorf("waitMs requires a filter and an integer between 0 and 30000")
		}
		waitMS = int(n)
	}
	tree, err := page.AwaitAgentSnapshot(ctx, time.Duration(waitMS)*time.Millisecond, func(c context.Context) (*openwebhands.SnapshotResult, error) {
		return page.AgentSnapshot(c, format.CaptureOptions(options))
	}, func(tree *openwebhands.SnapshotResult) bool {
		return openwebhands.FormatSnapshotTree(tree.FormattedTree, format) != ""
	})
	if err != nil {
		return nil, err
	}
	url, err := page.URL(ctx)
	if err != nil {
		return nil, err
	}
	s.snapshots.put(page.PageID(), hydration{url: url, xpathByID: tree.XPathMap})
	formatted := tree.FormattedTree
	if format.MaxDepth >= 0 || format.Filter != "" || format.Compact {
		formatted = openwebhands.FormatSnapshotTree(formatted, format)
	}
	// The page as a document, when the caller asks for it. The tree stays the
	// default: it is the format the reference prints, and the one ids come from.
	switch str(m, "format") {
	case "markdown":
		formatted = openwebhands.Markdown(formatted)
	case "cli":
		formatted = openwebhands.CLITree(formatted)
	}
	return &mcpsdk.CallToolResult{Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: formatted}}}, nil
}

// runAction is one entry of the run tool's actions array.
type runAction struct {
	Op     string          `json:"op"`
	ID     string          `json:"id"`
	Value  string          `json:"value"`
	Values json.RawMessage `json:"values"`
}

// handleRun applies actions by snapshot id and reports what Client reports:
// how many landed, and where the page ended up.
func (s *Server) handleRun(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	focusedFilter := str(m, "observe_filter")
	focusedFormat := openwebhands.SnapshotFormatOptions{MaxDepth: -1, Filter: focusedFilter, Context: 4}
	focusedWait := 10000
	for _, opt := range []struct {
		key string
		max int
		dst *int
	}{{"observe_context", 12, &focusedFormat.Context}, {"observe_wait_ms", 30000, &focusedWait}} {
		if raw, exists := m[opt.key]; exists {
			n, ok := raw.(float64)
			if focusedFilter == "" || !ok || n < 0 || n > float64(opt.max) || n != float64(int(n)) {
				return nil, fmt.Errorf("%s requires observe_filter and an integer in 0..%d", opt.key, opt.max)
			}
			*opt.dst = int(n)
		}
	}
	var expectation *openwebhands.AgentExpectation
	if raw, exists := m["expect"]; exists {
		encoded, err := json.Marshal(raw)
		if err != nil {
			return nil, err
		}
		var e openwebhands.AgentExpectation
		if err := json.Unmarshal(encoded, &e); err != nil {
			return nil, fmt.Errorf("invalid expect: %w", err)
		}
		if err := e.Validate(); err != nil {
			return nil, err
		}
		expectation = &e
	}
	if str(m, "op") == "verify" {
		if focusedFilter != "" {
			return nil, fmt.Errorf("use snapshot to perform a read-only filtered observation")
		}
		if expectation == nil {
			return nil, fmt.Errorf("verify requires expect")
		}
		page, err := s.activePage(ctx)
		if err != nil {
			return nil, err
		}
		v, err := page.AgentVerify(ctx, *expectation)
		if err != nil {
			return nil, err
		}
		return jsonResult(v)
	}
	observe := boolean(m, "observe", s.observeDefault) || focusedFilter != ""
	switch str(m, "op") {
	case "tabs", "get-href", "read":
		if focusedFilter != "" {
			return nil, fmt.Errorf("use snapshot to perform a read-only filtered observation")
		}
		if expectation != nil {
			return nil, fmt.Errorf("use op=verify for a read-only condition")
		}
		observe = false
	}
	result, err := s.handleRunCore(ctx, req)
	if err != nil || result == nil || result.IsError {
		return result, err
	}
	if expectation != nil {
		verifyCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
		page, e := s.activePage(verifyCtx)
		v := openwebhands.AgentVerification{State: "unavailable"}
		if e == nil {
			if got, e := page.AgentVerify(verifyCtx, *expectation); e == nil {
				v = got
			}
		}
		cancel()
		data, _ := json.Marshal(v)
		result.Content = append(result.Content, &mcpsdk.TextContent{Text: "Condition receipt: " + string(data)})
	}
	if !observe {
		return result, nil
	}
	obsBudget := 8 * time.Second
	if focusedFilter != "" {
		obsBudget += time.Duration(focusedWait) * time.Millisecond
	}
	obsCtx, cancel := context.WithTimeout(ctx, obsBudget)
	defer cancel()
	page, obsErr := s.activePage(obsCtx)
	if obsErr == nil {
		var tree *openwebhands.SnapshotResult
		var e error
		if focusedFilter != "" {
			tree, e = page.AwaitAgentSnapshot(obsCtx, time.Duration(focusedWait)*time.Millisecond, func(c context.Context) (*openwebhands.SnapshotResult, error) {
				return page.AgentSnapshot(c, focusedFormat.CaptureOptions(nil))
			}, func(t *openwebhands.SnapshotResult) bool {
				return openwebhands.FormatSnapshotTree(t.FormattedTree, focusedFormat) != ""
			})
		} else {
			tree, e = page.AgentSnapshot(obsCtx, &openwebhands.PageSnapshotOptions{})
		}
		if e == nil {
			url, e := page.URL(obsCtx)
			if e == nil {
				s.snapshots.put(page.PageID(), hydration{url: url, xpathByID: tree.XPathMap})
				if focusedFilter != "" {
					snippet := openwebhands.FormatSnapshotTree(tree.FormattedTree, focusedFormat)
					if snippet == "" {
						result.Content = append(result.Content, &mcpsdk.TextContent{Text: "Action returned, but no matching observation was found. Inspect current state before retrying."})
					} else {
						result.Content = append(result.Content, &mcpsdk.TextContent{Text: "Focused observation:\n" + snippet})
					}
					return result, nil
				}
				diff := s.snapshots.history.Delta(page.PageID()+"|mcp", tree.FormattedTree, url, false)
				result.Content = append(result.Content, &mcpsdk.TextContent{Text: openwebhands.FormatSnapshotChange(diff)})
				return result, nil
			}
		}
	}
	message := "Action returned, but observation was unavailable. Inspect current state before retrying."
	if focusedFilter != "" {
		message = "Action returned, but the requested focused observation was not observed. Inspect current state before retrying."
	}
	result.Content = append(result.Content, &mcpsdk.TextContent{Text: message})
	return result, nil
}

func (s *Server) handleRunCore(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	switch op := str(m, "op"); op {
	case "tabs", "tab-new", "tab-select", "tab-close":
		bctx, err := s.client.Browser().Context()
		if err != nil {
			return nil, err
		}
		mode := map[string]string{"tabs": "list", "tab-new": "new", "tab-select": "select", "tab-close": "close"}[op]
		tabs, err := bctx.AgentTabs(ctx, mode, str(m, "id"), str(m, "url"))
		if err != nil {
			return nil, err
		}
		if mode == "close" {
			s.snapshots.drop(str(m, "id"))
		}
		return jsonResult(map[string]any{"tabs": tabs})
	case "get-href":
		page, err := s.activePage(ctx)
		if err != nil {
			return nil, err
		}
		state, ok := s.snapshots.get(page.PageID())
		if !ok {
			return nil, fmt.Errorf("%s", noHydratedSnapshotError)
		}
		current, err := page.URL(ctx)
		if err != nil {
			return nil, err
		}
		if current != state.url {
			s.snapshots.drop(page.PageID())
			return nil, fmt.Errorf("%s", navigatedSnapshotError)
		}
		id := str(m, "id")
		selector := state.xpathByID[id]
		if selector == "" {
			return nil, fmt.Errorf(staleSnapshotIDTemplate, id)
		}
		value, err := page.InspectAgentTarget(ctx, selector, "attr", "href")
		if err != nil {
			return nil, err
		}
		href, ok := value.(string)
		if !ok || href == "" {
			return nil, fmt.Errorf("target has no href")
		}
		return jsonResult(map[string]any{"href": href, "page_url": current})
	}
	if str(m, "op") == "read" {
		page, err := s.activePage(ctx)
		if err != nil {
			return nil, err
		}
		result, err := page.ReadContent(ctx, contracts.ReadOptions{Format: str(m, "format"), Main: boolean(m, "main", false)})
		if err != nil {
			return nil, err
		}
		return jsonResult(result)
	}
	if str(m, "op") == "goto" {
		url := str(m, "url")
		if url == "" {
			return nil, fmt.Errorf("goto: url is required")
		}
		page, err := s.activePage(ctx)
		if err != nil {
			return nil, err
		}
		s.snapshots.drop(page.PageID())
		if _, err := page.AgentNavigate(ctx, url, nil); err != nil {
			return nil, err
		}
		actual, err := page.URL(ctx)
		if err != nil {
			return nil, err
		}
		observation := page.AgentObservation(ctx, "")
		if observation.URL != "" {
			actual = observation.URL
		}
		return jsonResult(map[string]any{"completed": 1, "url": actual, "observation": observation})
	}

	// Three ways in, easiest first. A sentence needs no lookup and no id — the
	// deterministic matcher resolves it against the page, and fails loudly when it
	// cannot. This is the shape other tools make you reach for a model to get.
	if instruction := str(m, "instruction"); instruction != "" {
		result, err := s.client.Act(ctx, openwebhands.ActInstruction(instruction), nil)
		if err != nil {
			return nil, err
		}
		url, _ := s.client.Browser().Context()
		current := ""
		if pages, err := url.Pages(ctx); err == nil && len(pages) > 0 {
			current, _ = pages[0].URL(ctx)
		}
		completed := 0
		if result.Data.Success {
			completed = 1
		}
		return jsonResult(map[string]any{
			"completed":          completed,
			"url":                current,
			"action_description": result.Data.ActionDescription,
			"message":            result.Data.Message,
		})
	}

	// A single action, flat: {"op":"click","id":"0-15"}. One handle, no array to
	// wrap it in.
	if op := str(m, "op"); op != "" {
		m["actions"] = []any{map[string]any{"op": op, "id": str(m, "id"), "value": str(m, "value")}}
	}

	if code := str(m, "code"); code != "" {
		if !s.allowCode {
			return nil, fmt.Errorf("run: code mode is turned off for this server; set allow_code: true (OPENWEBHANDS_ALLOW_CODE=1) to enable it")
		}
		page, err := s.activePage(ctx)
		if err != nil {
			return nil, err
		}
		result, err := page.RunCode(ctx, code, &openwebhands.RunCodeOptions{})
		if err != nil {
			return nil, err
		}
		return jsonResult(result.Value)
	}
	raw, ok := m["actions"].([]any)
	if !ok || len(raw) == 0 {
		return nil, fmt.Errorf("run: pass exactly one of code or actions")
	}
	actions := make([]runAction, 0, len(raw))
	for _, item := range raw {
		obj, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("run: every action must be an object with op and id")
		}
		encoded, err := json.Marshal(obj)
		if err != nil {
			return nil, fmt.Errorf("run: %w", err)
		}
		var a runAction
		if err := json.Unmarshal(encoded, &a); err != nil {
			return nil, fmt.Errorf("run: %w", err)
		}
		if a.Op == "" || a.ID == "" {
			return nil, fmt.Errorf("run: every action needs op and id")
		}
		actions = append(actions, a)
	}

	page, err := s.activePage(ctx)
	if err != nil {
		return nil, err
	}
	state, ok := s.snapshots.get(page.PageID())
	if !ok {
		return nil, fmt.Errorf("%s", noHydratedSnapshotError)
	}
	current, err := page.URL(ctx)
	if err != nil {
		return nil, err
	}
	if current != state.url {
		s.snapshots.drop(page.PageID())
		return nil, fmt.Errorf("%s", navigatedSnapshotError)
	}

	completed := 0
	for _, a := range actions {
		selector, ok := state.xpathByID[a.ID]
		if !ok || selector == "" {
			return nil, fmt.Errorf(staleSnapshotIDTemplate, a.ID)
		}
		if err := applyByID(ctx, page, selector, a); err != nil {
			return nil, err
		}
		completed++
	}

	url, err := page.URL(ctx)
	if err != nil {
		return nil, err
	}
	observation := page.AgentObservation(ctx, current)
	if observation.URL != "" {
		url = observation.URL
	}
	return jsonResult(map[string]any{"completed": completed, "url": url, "observation": observation})
}

// applyByID runs one action against a selector that a snapshot id resolved to.
func applyByID(ctx context.Context, page *openwebhands.Page, selector string, a runAction) error {
	return page.RunBoundAction(ctx, selector, openwebhands.BoundAction{Op: a.Op, Value: a.Value, Values: a.Values})
}
