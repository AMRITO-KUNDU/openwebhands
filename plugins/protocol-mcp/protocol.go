package mcp

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"agentbrowser/contracts"
	"agentbrowser/kernel"
)

type MCPProtocol struct {
	handlers *Handlers
}

func (p *MCPProtocol) Name() string { return "protocol-mcp" }

func (p *MCPProtocol) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:    "protocol-mcp",
		Version: "0.1.0",
		Language: "go",
		Entry:   ".",
		Provides: []string{"mcp"},
	}
}

func (p *MCPProtocol) Init(ctx context.Context, deps kernel.Dependencies) error {
	p.handlers = &Handlers{
		Mapper:     deps.Mapper,
		Dispatcher: deps.Dispatcher,
		Tab:        deps.Tab,
	}
	return nil
}

func (p *MCPProtocol) Start(ctx context.Context) error {
	server := mcp.NewServer(
		&mcp.Implementation{Name: "agentbrowser", Version: "v0.1.0"},
		nil,
	)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "browser_map",
		Description: "Return the current page's interactive elements as a numbered list. Call this first to see what you can interact with.",
	}, p.handlers.BrowserMap)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "browser_fill",
		Description: "Fill element [handle] with a value. Use the handle from browser_map.",
	}, p.handlers.BrowserFill)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "browser_click",
		Description: "Click element [handle]. Returns a delta showing what changed.",
	}, p.handlers.BrowserClick)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "browser_navigate",
		Description: "Navigate to a URL. Returns the new page URL and title.",
	}, p.handlers.BrowserNavigate)

	return server.Run(ctx, &mcp.StdioTransport{})
}

func (p *MCPProtocol) Stop(ctx context.Context) error { return nil }
