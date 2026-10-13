package mcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"agentbrowser/contracts"
	"agentbrowser/kernel"
)

// MCPProtocol implements kernel.Plugin and provides MCP server using mark3labs/mcp-go
type MCPProtocol struct {
	browser    contracts.Browser
	mapper     contracts.PageMapper
	dispatcher contracts.ActionDispatcher
	tab        contracts.Tab
	bus        contracts.EventBus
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
	return nil
}

func (p *MCPProtocol) Start(ctx context.Context) error {
	// Create MCP server with name and version
	s := server.NewMCPServer("agentbrowser", "0.1.0")

	// browser_map tool - returns interactive elements as numbered list
	s.AddTool(mcp.NewTool("browser_map",
		mcp.WithDescription("Return the current page's interactive elements as a numbered list. Call this first to see what you can interact with."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		state, err := p.mapper.Map(ctx, p.tab)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(formatState(state)), nil
	})

	// browser_fill tool - fills an element with a value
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
		return mcp.NewToolResultText(formatDelta(result.Delta)), nil
	})

	// browser_click tool - clicks an element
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
		return mcp.NewToolResultText(formatDelta(result.Delta)), nil
	})

	// browser_navigate tool - navigates to a URL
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
		return mcp.NewToolResultText(fmt.Sprintf("URL: %s, Title: %s", pageURL, result.Message)), nil
	})

	// Start the MCP server with stdio transport
	return server.ServeStdio(s)
}

func (p *MCPProtocol) Stop(ctx context.Context) error {
	return nil
}

// formatState formats a PageState as a numbered list
func formatState(state contracts.PageState) string {
	var sb strings.Builder
	for _, e := range state.Elements {
		sb.WriteString(fmt.Sprintf("[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
	}
	return sb.String()
}

// formatDelta formats a PageDelta as a diff string
func formatDelta(delta *contracts.PageDelta) string {
	if delta == nil {
		return ""
	}
	var sb strings.Builder
	for _, e := range delta.Added {
		sb.WriteString(fmt.Sprintf("+[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
	}
	for _, e := range delta.Removed {
		sb.WriteString(fmt.Sprintf("-[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
	}
	return sb.String()
}
