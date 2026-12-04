package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"openwebhands/contracts"
)

// What happened, and the one step only a person can do.
func (p *MCPProtocol) addInspectTools(addTool func(*mcp.Tool, mcp.ToolHandler)) {
// Inspection and the handoff: what happened, and the one step only a person can do.

	addTool(tool("browser_eval", "Run a JavaScript expression in the page and return its value.", req("script", "JavaScript expression to evaluate")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		script := argStr(req, "script")
		if script == "" {
			return nil, fmt.Errorf("script is required")
		}
		out, err := p.wsFor(ctx).Dispatcher().Eval(ctx, p.wsFor(ctx).Tab(), script)
		if err != nil {
			return nil, err
		}
		return textResult(out), nil
	})

	// browser_extract
	addTool(tool("browser_extract", "Extract named fields from the page by CSS selector.", req("fields", "JSON object of {field: cssSelector}")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		fields := argStr(req, "fields")
		if fields == "" {
			return nil, fmt.Errorf("fields is required")
		}
		out, err := p.wsFor(ctx).Dispatcher().Extract(ctx, p.wsFor(ctx).Tab(), fields)
		if err != nil {
			return nil, err
		}
		return textResult(out), nil
	})

	// browser_assert
	addTool(tool("browser_assert", "Evaluate a JavaScript condition and return PASS or FAIL. Use it to verify an action worked.", req("condition", "JavaScript expression expected to be truthy, e.g. document.querySelector('#done')")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		condition := argStr(req, "condition")
		if condition == "" {
			return nil, fmt.Errorf("condition is required")
		}
		res, err := p.wsFor(ctx).Dispatcher().Assert(ctx, p.wsFor(ctx).Tab(), condition)
		if err != nil {
			return nil, err
		}
		return textResult(res.Message), nil
	})

	// browser_screenshot
	addTool(tool("browser_screenshot", "Capture the page as an image (PNG). mark=true outlines every actionable element and labels it with its handle, so a vision model and the text name the same elements.", boolArg("full_page", "Capture the whole page (default false)"), boolArg("mark", "Outline and label actionable elements (default false)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ws := p.wsFor(ctx)
		if !argBool(req, "mark") {
			png, err := ws.Tab().Screenshot(ctx, argBool(req, "full_page"))
			if err != nil {
				return nil, err
			}
			return imageResult("screenshot", png, "image/png"), nil
		}
		// Describe the page first, so the picture carries exactly the handles the
		// text outline carries. A vision model and the text must name the same
		// elements, or grounding an action is guesswork.
		view, err := ws.Mapper().Look(ctx, ws.Tab())
		if err != nil {
			return nil, err
		}
		var marks []contracts.Grounding
		var legend strings.Builder
		for _, t := range view.Targets {
			loc, ok := ws.Mapper().Locator(t.Handle)
			if !ok {
				continue
			}
			marks = append(marks, contracts.Grounding{Identifier: loc, Label: t.Handle})
			fmt.Fprintf(&legend, "  [%s] %s %q\n", t.Handle, t.Role, t.Name)
		}
		if len(marks) == 0 {
			return nil, fmt.Errorf("nothing actionable to draw on this page")
		}
		img, err := ws.Tab().See(ctx, marks, argBool(req, "full_page"))
		if err != nil {
			return nil, err
		}
		return imageResult(
			fmt.Sprintf("annotated screenshot — each box is labelled with the handle to act on:\n%s", legend.String()),
			img, "image/png"), nil
	})

	// browser_ask
	addTool(tool("browser_ask", "Ask the person for the one thing the page is waiting on — a code to scan, a one-time code, or an approval — and use their answer. Call it with no arguments to see what is needed: it returns the part of the page that needs attention and says what to do. Then call it again with `answer`. Nothing is guessed and nothing is filled in for them.", str("answer", "What the person gave you. Omit it to ask.")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ws := p.wsFor(ctx)
		tab := ws.Tab()

		// The answer can arrive two ways and both are the same thing: the caller
		// passes it, or the person typed it into the live view's box. Neither is a
		// special case, which is the point.
		owner := contracts.ClientID(ctx)
		pending, havePending := contracts.PendingAskFor(owner)
		answer := argStr(req, "answer")
		if answer == "" && havePending {
			if v, ok := contracts.TakeAnswerFor(owner, pending.ID); ok {
				answer = v
			}
		}

		if answer != "" {
			if !havePending || pending.Field == "" {
				return textResult("I have an answer but nothing pending that takes one. Look at the page with browser_look."), nil
			}
			matches, rerr := ws.Mapper().Resolve(ctx, tab, pending.Field)
			if rerr != nil || len(matches) == 0 {
				return textResult(fmt.Sprintf("the answer is ready, but no field matching %q was found. Look at the page with browser_look.", pending.Field)), nil
			}
			res, ferr := ws.Dispatcher().Fill(ctx, tab, matches[0].Handle, answer)
			if ferr != nil {
				return nil, ferr
			}
			if !res.OK {
				return textResult("could not fill the answer: " + res.Message), nil
			}
			if _, kerr := ws.Dispatcher().Keys(ctx, tab, "Enter"); kerr != nil {
				return nil, kerr
			}
			contracts.ClearAskFor(owner)
			return textResult(fmt.Sprintf(
				"Put the person's answer into %q and pressed Enter.\n"+
					"Check the page with browser_look — if it says the code was wrong or expired, "+
					"call browser_ask again.", pending.Field)), nil
		}

		// Nothing to use yet: find what is needed, take a live picture of it, and
		// leave the question standing so the live view can show it.
		blk, _ := tab.FindBlock(ctx)
		if blk.Kind == "" {
			if havePending {
				contracts.ClearAskFor(owner)
				return textResult("the page is not waiting on anything now — it was " + pending.Detail + ". Carry on with browser_look."), nil
			}
			return textResult("nothing on this page needs a person. Carry on with browser_look."), nil
		}
		ask := contracts.Ask{
			ID:     fmt.Sprintf("ask-%d", time.Now().UnixNano()),
			Owner:  owner,
			Kind:   blk.Kind,
			Detail: blk.Detail,
			Field:  blk.Where,
		}
		if len(blk.Box) == 4 {
			if png, cerr := tab.CropPNG(ctx, blk.Box[0], blk.Box[1], blk.Box[2], blk.Box[3]); cerr == nil {
				ask.Image = png
			}
		}
		contracts.PostAsk(ask)

		what := "something only a person can give"
		switch blk.Kind {
		case "qr":
			what = "a code to scan — show it to the person and they scan it with their phone"
		case "code":
			what = "a one-time code the person received elsewhere"
			if ask.Field != "" {
				what += " (it goes into " + ask.Field + ")"
			}
		}
		caption := fmt.Sprintf(
			"The page is waiting on %s.\n"+
				"Below is a live picture of exactly that part of the page.\n"+
				"Open the live view and fill the box, or call browser_ask again with the answer.\n"+
				"The framework does not read anyone's messages and does not hold their credentials.",
			what)
		if len(ask.Image) == 0 {
			return textResult(caption), nil
		}
		return imageResult(caption, ask.Image, "image/png"), nil
	})

	// browser_act
	actTool := &mcp.Tool{
		Name:        "browser_act",
		Description: "Run caller-supplied actions in order. Each target may be a visible/accessibility name in the page's language or a handle. Names are resolved against the current page before each step; ambiguity stops the batch without guessing. Each step returns its page delta. This tool does not plan the task.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"steps": map[string]any{
					"type":     "array",
					"minItems": 1,
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"action": map[string]any{"type": "string", "enum": []string{"click", "fill", "select", "check", "uncheck", "navigate", "submit", "upload", "eval", "wait"}},
							"target": map[string]any{"type": "string", "description": "Visible/accessibility name in the page's language, or a handle from browser_look/browser_map"},
							"value":  map[string]any{"type": "string", "description": "Text, option, URL, file path, or condition, depending on action"},
						},
						"required": []string{"action"},
					},
				},
			},
			"required": []string{"steps"},
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"status":          map[string]any{"type": "string", "enum": []string{"completed", "stopped"}},
				"steps_total":     map[string]any{"type": "integer"},
				"steps_completed": map[string]any{"type": "integer"},
				"failed_step":     map[string]any{"type": "integer", "description": "One-based step number; present only when status is stopped"},
				"results": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"index":  map[string]any{"type": "integer", "description": "Zero-based step index"},
							"action": map[string]any{"type": "string"},
							"ok":     map[string]any{"type": "boolean"},
							"detail": map[string]any{"type": "string"},
							"delta": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"from_url": map[string]any{"type": "string"},
									"to_url":   map[string]any{"type": "string"},
									"added":    map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
									"removed":  map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
									"changed":  map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
								},
							},
						},
						"required": []string{"index", "action", "ok"},
					},
				},
			},
			"required": []string{"status", "steps_total", "steps_completed", "results"},
		},
	}
	addTool(actTool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		steps, err := stepsOf(req)
		if err != nil {
			return nil, err
		}
		ws := p.wsFor(ctx)
		results, err := ws.Dispatcher().Act(ctx, ws.Tab(), steps)
		if err != nil {
			return nil, err
		}
		failed := -1
		completed := 0
		for _, r := range results {
			if r.OK {
				completed++
			} else if failed < 0 {
				failed = r.Index
			}
		}
		status := "completed"
		head := fmt.Sprintf("completed %d of %d steps", completed, len(steps))
		if failed >= 0 {
			status = "stopped"
			head = fmt.Sprintf("stopped before step %d of %d (%d completed)", failed+1, len(steps), completed)
		}
		b, err := json.MarshalIndent(results, "", " ")
		if err != nil {
			return nil, err
		}
		structured := map[string]any{
			"status": status, "steps_total": len(steps), "steps_completed": completed, "results": results,
		}
		if failed >= 0 {
			structured["failed_step"] = failed + 1
		}
		return &mcp.CallToolResult{
			Content:           []mcp.Content{&mcp.TextContent{Text: head + "\n" + string(b)}},
			StructuredContent: structured,
		}, nil
	})

	// browser_console
	addTool(tool("browser_console", "Return the console messages captured from the page since the last clear — the framework records them so you do not have to."), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.obsFor(ctx) == nil {
			return nil, fmt.Errorf("observer not available")
		}
		return textResult(contracts.FormatConsole(p.obsFor(ctx).Console())), nil
	})

	// browser_network
	addTool(tool("browser_network", "Return the network requests observed by the page since the last clear."), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.obsFor(ctx) == nil {
			return nil, fmt.Errorf("observer not available")
		}
		return textResult(contracts.FormatNetwork(p.obsFor(ctx).Network())), nil
	})

	// browser_dialogs
	addTool(tool("browser_dialogs", "Return the JavaScript dialogs seen on the page. Dialogs are auto-dismissed so they cannot stall a run."), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.obsFor(ctx) == nil {
			return nil, fmt.Errorf("observer not available")
		}
		return textResult(contracts.FormatDialogs(p.obsFor(ctx).Dialogs())), nil
	})

	// browser_find
	addTool(tool("browser_find", "Find elements by description and get their refs.", req("query", "Text to match, a regular expression, or a role name"), str("by", "text | regex | role (default text)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		els, err := p.wsFor(ctx).Mapper().Find(ctx, p.wsFor(ctx).Tab(), argStr(req, "query"), argStrDef(req, "by", "text"))
		if err != nil {
			return nil, err
		}
		var sb strings.Builder
		for _, e := range els {
			fmt.Fprintf(&sb, "[%s] %s '%s'\n", e.Handle, e.Role, e.Name)
		}
		if sb.Len() == 0 {
			return textResult("no matches"), nil
		}
		return textResult(strings.TrimRight(sb.String(), "\n")), nil
	})

	// browser_block
	addTool(tool("browser_block", "Block requests whose URL matches the given patterns (comma-separated).", req("patterns", "Comma-separated URL patterns, e.g. *.png,*/ads/*")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var pats []string
		for _, s := range strings.Split(argStr(req, "patterns"), ",") {
			if s = strings.TrimSpace(s); s != "" {
				pats = append(pats, s)
			}
		}
		if err := p.wsFor(ctx).Tab().BlockURLs(ctx, pats); err != nil {
			return nil, err
		}
		return textResult(fmt.Sprintf("blocked %d pattern(s)", len(pats))), nil
	})

}
