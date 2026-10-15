package mcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"agentbrowser/contracts"
	"agentbrowser/kernel"
)

// MCPProtocol implements kernel.Plugin and provides an MCP server built on
// mark3labs/mcp-go.
type MCPProtocol struct {
	browser    contracts.Browser
	mapper     contracts.PageMapper
	dispatcher contracts.ActionDispatcher
	tab        contracts.Tab
	bus        contracts.EventBus
	session    contracts.SessionStore
}

func (p *MCPProtocol) Name() string { return "protocol-mcp" }

func (p *MCPProtocol) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "protocol-mcp",
		Version:  "0.1.0",
		Language: "go",
		Entry:    ".",
		Provides: []string{"mcp"},
	}
}

func (p *MCPProtocol) Init(ctx context.Context, deps kernel.Dependencies) error {
	p.browser = deps.Browser
	p.mapper = deps.Mapper
	p.dispatcher = deps.Dispatcher
	p.tab = deps.Tab
	p.bus = deps.Bus
	p.session = deps.Session
	return nil
}

// publish emits an event on the bus if one is wired.
func (p *MCPProtocol) publish(topic string, payload map[string]any) {
	if p.bus == nil {
		return
	}
	p.bus.Publish(topic, contracts.Event{
		Topic:     topic,
		Timestamp: time.Now(),
		Source:    p.Name(),
		Payload:   payload,
	})
}

func (p *MCPProtocol) Start(ctx context.Context) error {
	s := server.NewMCPServer("agentbrowser", "0.1.0", server.WithToolHandlerMiddleware(p.metricsMiddleware))

	// browser_map
	s.AddTool(mcp.NewTool("browser_map",
		mcp.WithDescription("Return the current page's interactive elements as a numbered list. Call this first to see what you can interact with."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		state, err := p.mapper.Map(ctx, p.tab)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(formatState(state)), nil
	})

	// browser_fill
	s.AddTool(mcp.NewTool("browser_fill",
		mcp.WithDescription("Fill element [handle] with a value. Use the handle from browser_map."),
		mcp.WithString("handle", mcp.Required(), mcp.Description("Element handle from browser_map")),
		mcp.WithString("value", mcp.Required(), mcp.Description("Text to fill into the element")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := req.GetString("handle", "")
		value := req.GetString("value", "")
		if handle == "" {
			return nil, fmt.Errorf("handle is required")
		}
		result, err := p.dispatcher.Fill(ctx, p.tab, handle, value)
		if err != nil {
			return nil, err
		}
		p.publish("action.after", map[string]any{"action": "fill", "handle": handle, "ok": result.OK})
		return mcp.NewToolResultText(result.Message), nil
	})

	// browser_click
	s.AddTool(mcp.NewTool("browser_click",
		mcp.WithDescription("Click element [handle]. Returns a delta showing what changed."),
		mcp.WithString("handle", mcp.Required(), mcp.Description("Element handle from browser_map")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := req.GetString("handle", "")
		if handle == "" {
			return nil, fmt.Errorf("handle is required")
		}
		result, err := p.dispatcher.Click(ctx, p.tab, handle)
		if err != nil {
			return nil, err
		}
		p.publish("action.after", map[string]any{"action": "click", "handle": handle, "ok": result.OK})
		return mcp.NewToolResultText(result.Message), nil
	})

	// browser_navigate
	s.AddTool(mcp.NewTool("browser_navigate",
		mcp.WithDescription("Navigate to a URL. Returns the new page URL and title."),
		mcp.WithString("url", mcp.Required(), mcp.Description("URL to navigate to")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url := req.GetString("url", "")
		if url == "" {
			return nil, fmt.Errorf("url is required")
		}
		result, err := p.dispatcher.Navigate(ctx, p.tab, url)
		if err != nil {
			return nil, err
		}
		pageURL, _ := p.tab.URL(ctx)
		info := fmt.Sprintf("URL: %s", pageURL)
		if result.Message != "" {
			info = fmt.Sprintf("URL: %s, Title: %s", pageURL, result.Message)
		}
		p.publish("navigate.after", map[string]any{"url": pageURL})
		return mcp.NewToolResultText(info), nil
	})

	// browser_read - readable page text, capped by a token budget
	s.AddTool(mcp.NewTool("browser_read",
		mcp.WithDescription("Read the current page's text (for understanding where to go next, not just interactive elements). Text is capped; page through long content with offset."),
		mcp.WithInteger("max_chars", mcp.Description("Maximum characters to return (default 8000)")),
		mcp.WithInteger("offset", mcp.Description("Start reading from this character offset")),
		mcp.WithString("selector", mcp.Description("CSS selector to restrict reading (default body)")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		content, err := p.mapper.Read(ctx, p.tab, contracts.ReadOptions{
			MaxChars: req.GetInt("max_chars", 0),
			Offset:   req.GetInt("offset", 0),
			Selector: req.GetString("selector", ""),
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
		return mcp.NewToolResultText(sb.String()), nil
	})

	// browser_wait - wait for a page condition (resilience, not guessing)
	s.AddTool(mcp.NewTool("browser_wait",
		mcp.WithDescription("Wait until a JavaScript expression is truthy (e.g. \"document.querySelector('#done') !== null\") or the timeout elapses. Prefer this to guessing/sleeping."),
		mcp.WithString("condition", mcp.Required(), mcp.Description("JavaScript expression that becomes truthy when the page is ready")),
		mcp.WithInteger("timeout_ms", mcp.Description("Timeout in milliseconds (default 30000)")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		condition := req.GetString("condition", "")
		if condition == "" {
			return nil, fmt.Errorf("condition is required")
		}
		timeout := time.Duration(req.GetInt("timeout_ms", 30000)) * time.Millisecond
		if err := p.tab.WaitFor(ctx, condition, timeout); err != nil {
			return nil, err
		}
		return mcp.NewToolResultText("condition met"), nil
	})

	// browser_back
	s.AddTool(mcp.NewTool("browser_back",
		mcp.WithDescription("Go back to the previous page in history."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := p.tab.Back(ctx); err != nil {
			return nil, err
		}
		u, _ := p.tab.URL(ctx)
		p.publish("navigate.after", map[string]any{"url": u, "action": "back"})
		return mcp.NewToolResultText("URL: " + u), nil
	})

	// browser_forward
	s.AddTool(mcp.NewTool("browser_forward",
		mcp.WithDescription("Go forward to the next page in history."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := p.tab.Forward(ctx); err != nil {
			return nil, err
		}
		u, _ := p.tab.URL(ctx)
		p.publish("navigate.after", map[string]any{"url": u, "action": "forward"})
		return mcp.NewToolResultText("URL: " + u), nil
	})

	// browser_reload
	s.AddTool(mcp.NewTool("browser_reload",
		mcp.WithDescription("Reload the current page."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := p.tab.Reload(ctx); err != nil {
			return nil, err
		}
		u, _ := p.tab.URL(ctx)
		p.publish("navigate.after", map[string]any{"url": u, "action": "reload"})
		return mcp.NewToolResultText("URL: " + u), nil
	})

	// browser_snapshot - accessibility tree as compact text
	s.AddTool(mcp.NewTool("browser_snapshot",
		mcp.WithDescription("Return the page's accessibility tree as compact text (roles + names). An engine-native, LLM-friendly view of a page for understanding it."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		txt, err := p.mapper.Snapshot(ctx, p.tab)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(txt), nil
	})

	// browser_storage_save - persist cookies + localStorage
	s.AddTool(mcp.NewTool("browser_storage_save",
		mcp.WithDescription("Save the current session (cookies + localStorage) to a file, so it can be restored later instead of logging in again."),
		mcp.WithString("path", mcp.Required(), mcp.Description("File path to write the session to")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.session == nil {
			return nil, fmt.Errorf("session store is not available")
		}
		path := req.GetString("path", "")
		if path == "" {
			return nil, fmt.Errorf("path is required")
		}
		st, err := p.session.Save(ctx, path)
		if err != nil {
			return nil, err
		}
		p.publish("session.saved", map[string]any{"path": path, "cookies": len(st.Cookies)})
		return mcp.NewToolResultText(fmt.Sprintf("saved %d cookies to %s", len(st.Cookies), path)), nil
	})

	// browser_storage_load - restore a saved session
	s.AddTool(mcp.NewTool("browser_storage_load",
		mcp.WithDescription("Restore a previously saved session (cookies + localStorage) from a file."),
		mcp.WithString("path", mcp.Required(), mcp.Description("File path to read the session from")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.session == nil {
			return nil, fmt.Errorf("session store is not available")
		}
		path := req.GetString("path", "")
		if path == "" {
			return nil, fmt.Errorf("path is required")
		}
		if err := p.session.Load(ctx, path); err != nil {
			return nil, err
		}
		return mcp.NewToolResultText("session restored from " + path), nil
	})

	return server.ServeStdio(s)
}

func (p *MCPProtocol) Stop(ctx context.Context) error { return nil }

// metricsMiddleware times every tool call and publishes a tool.call event for
// the observability plugin. It also records the size of the returned text as a
// rough token count.
func (p *MCPProtocol) metricsMiddleware(next server.ToolHandlerFunc) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		name := req.Params.Name
		start := time.Now()
		res, err := next(ctx, req)
		status := "ok"
		if err != nil {
			status = "error"
		}
		tokens := 0
		if res != nil {
			for _, c := range res.Content {
				if tc, ok := c.(mcp.TextContent); ok {
					tokens += len(tc.Text)
				}
			}
		}
		p.publish("tool.call", map[string]any{
			"tool":        name,
			"duration_ms": time.Since(start).Milliseconds(),
			"status":      status,
			"tokens":      tokens / 4,
		})
		return res, err
	}
}

// formatState formats a PageState as a numbered list.
func formatState(state contracts.PageState) string {
	var sb strings.Builder
	for _, e := range state.Elements {
		sb.WriteString(fmt.Sprintf("[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
	}
	return sb.String()
}
