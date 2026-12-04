package mcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"openwebhands/contracts"
)

// What the page says, and waiting for it to say it.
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
