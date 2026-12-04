package mcp

import (
	"context"
	"fmt"
	"strings"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"openwebhands/contracts"
)

// Forms, uploads, tabs and saved storage.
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
