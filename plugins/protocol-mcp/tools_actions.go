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

// What an agent does to a page.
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
