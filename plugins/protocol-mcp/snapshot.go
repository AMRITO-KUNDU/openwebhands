package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"openwebhands/sdk"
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
	mu     sync.Mutex
	byPage map[string]hydration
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
}

func snapshotTool() *mcpsdk.Tool {
	return tool("snapshot",
		"The page as a tree, one line per node, each with a bracketed id — the format Client's agents read. Act on those ids with run, or read the tree and decide. Call it after every navigation or page change.",
		map[string]any{
			"includeIframes": prop("boolean", "Accepted for compatibility; this build renders the top document, and observe returns controls inside frames."),
			"filter":         prop("string", "Keep only lines matching a substring, or a /regexp/."),
			"maxDepth":       prop("integer", "Keep lines at this depth or shallower."),
			"compact":        prop("boolean", "Drop the lines that carry nothing an action can use."),
		})
}

func runTool() *mcpsdk.Tool {
	return tool("run",
		"Act on the ids a snapshot printed: pass actions, one object each with op (click, fill, type, select, press, hover, check, uncheck, scroll_to), id, and value or values. Returns {completed, url}. Code mode is not available in this build.",
		map[string]any{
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
			"code": prop("string", "Accepted for compatibility; refused, because this build has no JavaScript execution surface."),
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
	tree, err := page.Snapshot(ctx, options)
	if err != nil {
		return nil, err
	}
	url, err := page.URL(ctx)
	if err != nil {
		return nil, err
	}
	s.snapshots.put(page.PageID(), hydration{url: url, xpathByID: tree.XPathMap})

	formatted := tree.FormattedTree
	format := openwebhands.SnapshotFormatOptions{MaxDepth: -1, Compact: boolean(m, "compact", false), Filter: str(m, "filter")}
	if depth, ok := m["maxDepth"].(float64); ok {
		format.MaxDepth = int(depth)
	}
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
	return jsonResult(map[string]any{"completed": completed, "url": url})
}

// applyByID runs one action against a selector that a snapshot id resolved to.
func applyByID(ctx context.Context, page *openwebhands.Page, selector string, a runAction) error {
	loc := page.Locator(selector)
	switch strings.ToLower(a.Op) {
	case "click":
		return loc.Click(ctx, nil)
	case "fill":
		return loc.Fill(ctx, a.Value, nil)
	case "type":
		return loc.Type(ctx, a.Value, nil)
	case "press":
		return loc.Press(ctx, a.Value, nil)
	case "hover":
		return loc.Hover(ctx, nil)
	case "check":
		return loc.Check(ctx, nil)
	case "uncheck":
		return loc.Uncheck(ctx, nil)
	case "scroll_to":
		return loc.ScrollTo(ctx, nil)
	case "select":
		return loc.SelectOption(ctx, optionValues(a.Values), nil)
	}
	return fmt.Errorf("run: unsupported op %q (click, fill, type, select, press, hover, check, uncheck, scroll_to)", a.Op)
}

// optionValues accepts the option as one string or a list, because both appear in
// the wild and a caller should not have to know which.
func optionValues(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var one string
	if err := json.Unmarshal(raw, &one); err == nil {
		return []string{one}
	}
	var many []string
	if err := json.Unmarshal(raw, &many); err == nil {
		return many
	}
	return nil
}
