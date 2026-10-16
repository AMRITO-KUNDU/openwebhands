// Package mcphttp serves the agentbrowser tool surface over MCP Streamable HTTP,
// so many agents can share one browser daemon instead of each spawning its own
// stdio process. The tools are identical to the stdio transport's — they are
// built once, in the MCP plugin, and served here.
package mcphttp

import (
	"context"
	"errors"
	"net/http"
	"time"

	"agentbrowser/contracts"
	"agentbrowser/kernel"
	mcp "agentbrowser/plugins/protocol-mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Protocol implements kernel.Plugin.
type Protocol struct {
	addr string
	deps kernel.Dependencies
	srv  *server.StreamableHTTPServer
}

// New creates an HTTP transport that will listen on addr (default ":8080").
func New(addr string) *Protocol {
	if addr == "" {
		addr = ":8080"
	}
	return &Protocol{addr: addr}
}

func (h *Protocol) Name() string { return "protocol-http" }

func (h *Protocol) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "protocol-http",
		Version:  "0.1.0",
		Language: "go",
		Entry:    ".",
		Provides: []string{"mcp-http"},
	}
}

func (h *Protocol) Init(ctx context.Context, deps kernel.Dependencies) error {
	h.deps = deps
	return nil
}

// Start builds the shared tool surface and begins serving. It returns once the
// listener is up, so the caller can carry on — the browser still connects lazily
// on the first tool call.
func (h *Protocol) Start(ctx context.Context) error {
	s, err := mcp.BuildServer(h.deps)
	if err != nil {
		return err
	}
	h.srv = server.NewStreamableHTTPServer(s)
	errCh := make(chan error, 1)
	go func() { errCh <- h.srv.Start(h.addr) }()
	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-time.After(150 * time.Millisecond):
		return nil
	}
}

func (h *Protocol) Stop(ctx context.Context) error {
	if h.srv == nil {
		return nil
	}
	return h.srv.Shutdown(ctx)
}
