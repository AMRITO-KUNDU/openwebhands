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

// Tool registration, grouped by what the tools are for.
//
// This was one 841-line function that registered 34 tools in a single body: the
// shape of the surface was invisible because everything was in one place.


func (p *MCPProtocol) addActionTools(addTool func(*mcp.Tool, mcp.ToolHandler)) {
// The verbs: what an agent does to a page.

	// browser_fill
	addTool(tool("browser_fill", "Type into a field. Prefer `target` — use the field's accessible name as shown on the page, in its original language and script. The framework finds it, so there is no ref to remember. `handle` is also accepted.", str("target", "The field's accessible name as shown on the page, in its original language and script"), str("handle", "Element handle from browser_look or browser_map"), req("value", "Text to fill into the element")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle, err := p.elementFor(ctx, req)
		if err != nil {
			return nil, err
		}
		value := argStr(req, "value")
		result, err := p.wsFor(ctx).Dispatcher().Fill(ctx, p.wsFor(ctx).Tab(), handle, value)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "fill", "handle": handle, "ok": result.OK})
		return textResult(resultText(result)), nil
	})

	// browser_click
	addTool(tool("browser_click", "Click something on the page by its accessible name as shown there, in its original language and script, or by handle.", str("target", "The element's accessible name as shown on the page, in its original language and script"), str("handle", "Element handle from browser_look or browser_map")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle, err := p.elementFor(ctx, req)
		if err != nil {
			return nil, err
		}
		result, err := p.wsFor(ctx).Dispatcher().Click(ctx, p.wsFor(ctx).Tab(), handle)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "click", "handle": handle, "ok": result.OK})
		return textResult(resultText(result)), nil
	})

	// browser_navigate
	// browser_record
	addTool(tool("browser_record", "Record the session to a file, for the run nobody was watching. Frames are written as JPEGs with a manifest; an MP4 is also produced when ffmpeg is on PATH. `action` is start or stop.", str("action", "start | stop"), str("dir", "Directory to write to (start)"), num("interval_ms", "Milliseconds between frames (start, default 400)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if contracts.ClientID(ctx) != "" {
			return nil, fmt.Errorf("browser_record is unavailable to tenant-scoped HTTP clients because the recorder is process-global")
		}
		rec := p.recorder
		if rec == nil {
			return textResult("recording is not available in this build"), nil
		}
		switch argStr(req, "action") {
		case "start":
			ms := argInt(req, "interval_ms")
			if ms <= 0 {
				ms = 400
			}
			if err := rec.Start(p.wsFor(ctx).Tab(), argStr(req, "dir"), time.Duration(ms)*time.Millisecond); err != nil {
				return nil, err
			}
			return textResult("recording"), nil
		case "stop":
			sum, err := rec.Stop()
			if err != nil {
				return nil, err
			}
			return textResult(fmt.Sprintf("recorded %d frames over %.1fs to %s%s", sum.Frames, sum.Seconds, sum.Dir, videoNote(sum))), nil
		default:
			return nil, fmt.Errorf("action must be start or stop")
		}
	})

	// browser_webmcp
	addTool(tool("browser_webmcp", "The page's own tools, offered to agents through navigator.modelContext. With no `name`, lists them. With a `name`, calls it — cheaper and steadier than driving the UI that wraps it.", str("name", "Tool to call; omit to list"), str("arguments", "JSON object of arguments for the call")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		tab := p.wsFor(ctx).Tab()
		name := argStr(req, "name")
		if name == "" {
			tools, err := tab.WebMCPTools(ctx)
			if err != nil {
				return nil, err
			}
			if len(tools) == 0 {
				return textResult("this page exposes no tools to agents"), nil
			}
			var sb strings.Builder
			for _, tl := range tools {
				fmt.Fprintf(&sb, "%s", tl.Name)
				if tl.Description != "" {
					fmt.Fprintf(&sb, " — %s", tl.Description)
				}
				if tl.Schema != "" {
					fmt.Fprintf(&sb, "\n    args: %s", tl.Schema)
				}
				sb.WriteString("\n")
			}
			return textResult(sb.String()), nil
		}
		var args map[string]any
		if raw := argStr(req, "arguments"); raw != "" {
			if err := json.Unmarshal([]byte(raw), &args); err != nil {
				return nil, fmt.Errorf("arguments must be a JSON object: %w", err)
			}
		}
		out, err := tab.WebMCPCall(ctx, name, args)
		if err != nil {
			return nil, err
		}
		return textResult(out), nil
	})

	// browser_scroll
	addTool(tool("browser_scroll", "Move the page by a number of pixels. A look only describes what is on screen, so use this to reach anything below the fold. `dy` is pixels down (negative scrolls up), `dx` is pixels right.", num("dy", "Pixels down (negative scrolls up). A screenful is about 800."), num("dx", "Pixels right (default 0)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ws := p.wsFor(ctx)
		result, err := ws.Dispatcher().Scroll(ctx, ws.Tab(), argFloat(req, "dx"), argFloat(req, "dy"))
		if err != nil {
			return nil, err
		}
		return textResult(resultText(result)), nil
	})

	// browser_keys
	addTool(tool("browser_keys", "Press a key or a chord — Enter to submit, Escape to dismiss a dialog, Tab to move on, Control+A to select all. Use it whenever a control only responds to the keyboard.", req("keys", "Key or chord, e.g. \"Enter\", \"Escape\", \"Tab\", \"Control+A\"")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := p.wsFor(ctx).Dispatcher().Keys(ctx, p.wsFor(ctx).Tab(), argStr(req, "keys"))
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "keys", "keys": argStr(req, "keys"), "ok": result.OK})
		return textResult(resultText(result)), nil
	})

	// browser_hover
	addTool(tool("browser_hover", "Move the pointer over an element without pressing.", str("target", "The element's visible name, e.g. \"Products\""), str("handle", "Element handle from browser_look or browser_map")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle, err := p.elementFor(ctx, req)
		if err != nil {
			return nil, err
		}
		result, err := p.wsFor(ctx).Dispatcher().Hover(ctx, p.wsFor(ctx).Tab(), handle)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "hover", "handle": handle, "ok": result.OK})
		return textResult(resultText(result)), nil
	})

	// browser_drag
	addTool(tool("browser_drag", "Drag an element by a number of pixels — for sliders, drag handles, sortable rows and drag-and-drop targets.", str("target", "The element's visible name, e.g. \"Volume\""), str("handle", "Element handle from browser_look or browser_map"), numReq("dx", "Pixels to move horizontally (negative moves left)"), numReq("dy", "Pixels to move vertically (negative moves up)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle, err := p.elementFor(ctx, req)
		if err != nil {
			return nil, err
		}
		result, err := p.wsFor(ctx).Dispatcher().Drag(ctx, p.wsFor(ctx).Tab(), handle, argFloat(req, "dx"), argFloat(req, "dy"))
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "drag", "handle": handle, "ok": result.OK})
		return textResult(resultText(result)), nil
	})

	addTool(tool("browser_navigate", "Navigate to a URL. Tenant-scoped HTTP clients may use HTTP(S) and about:blank only.", req("url", "URL to navigate to")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url := argStr(req, "url")
		if url == "" {
			return nil, fmt.Errorf("url is required")
		}
		if contracts.ClientID(ctx) != "" {
			if err := validateTenantNavigationURL(url); err != nil {
				return nil, err
			}
		}
		result, err := p.wsFor(ctx).Dispatcher().Navigate(ctx, p.wsFor(ctx).Tab(), url)
		if err != nil {
			return nil, err
		}
		pageURL, _ := p.wsFor(ctx).Tab().URL(ctx)
		p.publish(ctx, "navigate.after", map[string]any{"url": pageURL})

		// Delta summary first (what changed from the previous page).
		out := "URL: " + pageURL
		if d := deltaText(result); d != "" {
			out += "\n" + d
		}

		// Mini page summary: gives the agent immediate context without a second round-trip.
		// Capped at 10 targets to keep the response lean (Article V: delta-only by default).
		if view, lerr := p.wsFor(ctx).Mapper().Look(ctx, p.wsFor(ctx).Tab()); lerr == nil && len(view.Targets) > 0 {
			var sb strings.Builder
			fmt.Fprintf(&sb, "\nPage: %q\n", view.Title)
			const previewCap = 10
			visible := contracts.FilterBoilerplate(view.Targets)
			for i, e := range visible {
				if i >= previewCap {
					fmt.Fprintf(&sb, "  … and %d more (call browser_look for the full view)\n", len(visible)-previewCap)
					break
				}
				fmt.Fprintf(&sb, "  %s", contracts.TargetLine(e))
			}
			out += sb.String()
		}

		return textResult(out), nil
	})

	// browser_read - readable page text, capped by a token budget
}

func (p *MCPProtocol) addReadTools(addTool func(*mcp.Tool, mcp.ToolHandler)) {
// Reading: what the page says, and waiting for it to say it.

	addTool(tool("browser_read", "Read the current page's text (for understanding where to go next, not just interactive elements).", intArg("max_chars", "Maximum characters to return (default 8000)"), intArg("offset", "Start reading from this character offset"), str("selector", "CSS selector to restrict reading (default body)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		content, err := p.wsFor(ctx).Mapper().Read(ctx, p.wsFor(ctx).Tab(), contracts.ReadOptions{
			MaxChars: argInt(req, "max_chars"),
			Offset:   argInt(req, "offset"),
			Selector: argStr(req, "selector"),
		})
		if err != nil {
			return nil, err
		}
		var sb strings.Builder
		fmt.Fprintf(&sb, "URL: %s\nTitle: %s\n", content.URL, content.Title)
		sb.WriteString(content.Text)
		if content.Truncated {
			fmt.Fprintf(&sb, "\n\n[truncated at %d of %d chars; continue with offset=%d]",
				len(content.Text), content.TotalChars, len(content.Text))
		}
		return textResult(sb.String()), nil
	})

	// browser_wait - wait for a page condition (resilience, not guessing)
	addTool(tool("browser_wait", "Wait until a JavaScript expression is truthy (e.g.", req("condition", "JavaScript expression that becomes truthy when the page is ready"), intArg("timeout_ms", "Timeout in milliseconds (default 30000)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		condition := argStr(req, "condition")
		if condition == "" {
			return nil, fmt.Errorf("condition is required")
		}
		timeout := time.Duration(argIntDef(req, "timeout_ms", 30000)) * time.Millisecond
		if err := p.wsFor(ctx).Tab().WaitFor(ctx, condition, timeout); err != nil {
			return nil, err
		}
		return textResult("condition met"), nil
	})

	// browser_back
	addTool(tool("browser_back", "Go back to the previous page in history."), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := p.wsFor(ctx).Tab().Back(ctx); err != nil {
			return nil, err
		}
		u, _ := p.wsFor(ctx).Tab().URL(ctx)
		p.publish(ctx, "navigate.after", map[string]any{"url": u, "action": "back"})
		return textResult("URL: " + u), nil
	})

	// browser_forward
	addTool(tool("browser_forward", "Go forward to the next page in history."), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := p.wsFor(ctx).Tab().Forward(ctx); err != nil {
			return nil, err
		}
		u, _ := p.wsFor(ctx).Tab().URL(ctx)
		p.publish(ctx, "navigate.after", map[string]any{"url": u, "action": "forward"})
		return textResult("URL: " + u), nil
	})

	// browser_reload
	addTool(tool("browser_reload", "Reload the current page."), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := p.wsFor(ctx).Tab().Reload(ctx); err != nil {
			return nil, err
		}
		u, _ := p.wsFor(ctx).Tab().URL(ctx)
		p.publish(ctx, "navigate.after", map[string]any{"url": u, "action": "reload"})
		return textResult("URL: " + u), nil
	})

	// browser_snapshot - accessibility tree as compact text
	addTool(tool("browser_download", "Click something that produces a file, and return the file.", str("target", "The element's visible name, e.g. \"Download receipt\""), str("handle", "Element handle from browser_look or browser_map"), str("dir", "Where to save it (default: a temp directory)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if contracts.ClientID(ctx) != "" {
			return nil, fmt.Errorf("browser_download is unavailable to tenant-scoped HTTP clients because CDP download capture is process-global")
		}
		dir := argStr(req, "dir")
		if contracts.ClientID(ctx) != "" {
			if dir == "" {
				dir = "downloads"
			}
			var err error
			dir, err = scopedTenantPath(ctx, dir, scopedWriteDir)
			if err != nil {
				return nil, err
			}
		}
		handle, err := p.elementFor(ctx, req)
		if err != nil {
			return nil, err
		}
		dl, err := p.browser.WaitDownload(ctx, dir, func() error {
			_, cerr := p.wsFor(ctx).Dispatcher().Click(ctx, p.wsFor(ctx).Tab(), handle)
			return cerr
		})
		if err != nil {
			return nil, err
		}
		return textResult(fmt.Sprintf("downloaded %s (%d bytes) to %s", dl.Name, dl.Bytes, dl.Path)), nil
	})

	addTool(tool("browser_look", "See what is on the page and act by name — no ref needed.", str("mode", "compact (default): one line per actionable element. full: the whole page in reading order."), str("query", "Only elements whose role, name or destination match these words")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		view, err := p.wsFor(ctx).Mapper().Look(ctx, p.wsFor(ctx).Tab())
		if err != nil {
			return nil, err
		}
		// The lean list is the default. A caller that wants the whole page in
		// reading order asks for it; the common case is "what can I act on", and
		// paying for the full outline every step is the wrong default.
		if !strings.EqualFold(strings.TrimSpace(argStr(req, "mode")), "full") {
			// A query is how a caller asks a smaller question. Grounding is where
			// agents lose accuracy, and a list of the twelve elements that could
			// matter beats four hundred the model has to search.
			if q := argStr(req, "query"); q != "" {
				return textResult(view.CompactMatching(q)), nil
			}
			return textResult(view.Compact()), nil
		}
		return textResult(view.Outline), nil
	})

	// browser_storage_save - persist cookies + localStorage
}

func (p *MCPProtocol) addSessionTools(addTool func(*mcp.Tool, mcp.ToolHandler)) {
// Session: forms, uploads, tabs and saved storage.

	addTool(tool("browser_storage_save", "Save the current session (cookies + localStorage) to a file, so it can be restored later instead of logging in again.", req("path", "File path to write the session to")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if contracts.ClientID(ctx) != "" {
			return nil, fmt.Errorf("browser_storage_save is unavailable to tenant-scoped HTTP clients because the session store is process-global")
		}
		if p.session == nil {
			return nil, fmt.Errorf("session store is not available")
		}
		path := argStr(req, "path")
		if path == "" {
			return nil, fmt.Errorf("path is required")
		}
		path, err := scopedTenantPath(ctx, path, scopedWriteFile)
		if err != nil {
			return nil, err
		}
		st, err := p.session.Save(ctx, path)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "session.saved", map[string]any{"path": path, "cookies": len(st.Cookies)})
		return textResult(fmt.Sprintf("saved %d cookies to %s", len(st.Cookies), path)), nil
	})

	// browser_storage_load - restore a saved session
	addTool(tool("browser_storage_load", "Restore a previously saved session (cookies + localStorage) from a file.", req("path", "File path to read the session from")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if contracts.ClientID(ctx) != "" {
			return nil, fmt.Errorf("browser_storage_load is unavailable to tenant-scoped HTTP clients because the session store is process-global")
		}
		if p.session == nil {
			return nil, fmt.Errorf("session store is not available")
		}
		path := argStr(req, "path")
		if path == "" {
			return nil, fmt.Errorf("path is required")
		}
		path, err := scopedTenantPath(ctx, path, scopedReadFile)
		if err != nil {
			return nil, err
		}
		if err := p.session.Load(ctx, path); err != nil {
			return nil, err
		}
		return textResult("session restored from " + path), nil
	})

	// browser_select
	addTool(tool("browser_select", "Select an option in a dropdown by visible text or value. Returns only what changed.", req("handle", "Element handle from browser_map/browser_snapshot"), req("value", "Option text or value to select")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := argStr(req, "handle")
		value := argStr(req, "value")
		if handle == "" || value == "" {
			return nil, fmt.Errorf("handle and value are required")
		}
		res, err := p.wsFor(ctx).Dispatcher().Select(ctx, p.wsFor(ctx).Tab(), handle, value)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "select", "handle": handle, "ok": res.OK})
		return textResult(resultText(res)), nil
	})

	// browser_check
	addTool(tool("browser_check", "Set a checkbox or radio to a state (default: check it).", req("handle", "Element handle from browser_map/browser_snapshot"), boolArg("checked", "Desired state (default true)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := argStr(req, "handle")
		if handle == "" {
			return nil, fmt.Errorf("handle is required")
		}
		checked := argBoolDef(req, "checked", true)
		res, err := p.wsFor(ctx).Dispatcher().Check(ctx, p.wsFor(ctx).Tab(), handle, checked)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "check", "handle": handle, "ok": res.OK})
		return textResult(resultText(res)), nil
	})

	// browser_upload
	addTool(tool("browser_upload", "Set files on a file input.", req("handle", "Element handle of the file input"), req("path", "File path to upload")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := argStr(req, "handle")
		path := argStr(req, "path")
		if handle == "" || path == "" {
			return nil, fmt.Errorf("handle and path are required")
		}
		path, err := scopedTenantPath(ctx, path, scopedReadFile)
		if err != nil {
			return nil, err
		}
		res, err := p.wsFor(ctx).Dispatcher().Upload(ctx, p.wsFor(ctx).Tab(), handle, path)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "upload", "handle": handle, "ok": res.OK})
		return textResult(resultText(res)), nil
	})

	// browser_submit
	addTool(tool("browser_submit", "Submit the form containing the given element. Returns only what changed.", req("handle", "Element handle inside the form")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := argStr(req, "handle")
		if handle == "" {
			return nil, fmt.Errorf("handle is required")
		}
		res, err := p.wsFor(ctx).Dispatcher().Submit(ctx, p.wsFor(ctx).Tab(), handle)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "submit", "handle": handle, "ok": res.OK})
		return textResult(resultText(res)), nil
	})

	// browser_tabs
	addTool(tool("browser_tabs", "Manage tabs: list, open, switch or close. Multi-page work happens across tabs.", req("action", "list | open | switch | close"), str("id", "Tab id, for switch and close")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if contracts.ClientID(ctx) != "" {
			return nil, fmt.Errorf("browser_tabs is unavailable to HTTP tenants because this tab manager is process-global")
		}
		action := argStrDef(req, "action", "list")
		switch action {
		case "list":
			tabs, err := p.browser.Tabs(ctx)
			if err != nil {
				return nil, err
			}
			curID := ""
			if cur, err := p.browser.CurrentTab(ctx); err == nil && cur != nil {
				curID = cur.ID()
			}
			var sb strings.Builder
			for _, t := range tabs {
				mark := " "
				if t.ID() == curID {
					mark = "*"
				}
				fmt.Fprintf(&sb, "%s %s\n", mark, t.ID())
			}
			return textResult(strings.TrimRight(sb.String(), "\n")), nil
		case "open":
			t, err := p.browser.OpenTab(ctx)
			if err != nil {
				return nil, err
			}
			p.wsFor(ctx).SetTab(t)
			return textResult("opened " + t.ID()), nil
		case "switch":
			id := argStr(req, "id")
			if id == "" {
				return nil, fmt.Errorf("id is required")
			}
			if err := p.browser.SwitchTab(ctx, id); err != nil {
				return nil, err
			}
			if t, err := p.browser.CurrentTab(ctx); err == nil {
				p.wsFor(ctx).SetTab(t)
			}
			return textResult("switched to " + id), nil
		case "close":
			id := argStr(req, "id")
			if id == "" {
				return nil, fmt.Errorf("id is required")
			}
			if err := p.browser.CloseTab(ctx, id); err != nil {
				return nil, err
			}
			if t, err := p.browser.CurrentTab(ctx); err == nil {
				p.wsFor(ctx).SetTab(t)
			} else {
				p.wsFor(ctx).SetTab(nil)
			}
			return textResult("closed " + id), nil
		default:
			return nil, fmt.Errorf("unknown action %q (want list|open|switch|close)", action)
		}
	})

	// browser_eval
}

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
