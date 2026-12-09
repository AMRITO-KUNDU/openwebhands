package openwebhands

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"openwebhands/contracts"
)

// WebMCP: the tools a page offers to agents through navigator.modelContext.
//
// It is the page doing the describing, instead of the agent guessing from the
// DOM — when a site supports it, it is the most reliable surface there is.

// WebMCPTool is one tool a page exposes.
type WebMCPTool = contracts.WebMCPTool

// Tools lists the WebMCP tools the page has registered.
func (p *Page) Tools(ctx context.Context) ([]WebMCPTool, error) {
	provider, ok := p.tab.(contracts.WebMCPProvider)
	if !ok {
		return nil, errors.New("tools: this driver cannot read WebMCP tools")
	}
	tools, err := provider.WebMCPTools(ctx)
	if err != nil {
		return nil, fmt.Errorf("tools: %w", err)
	}
	if tools == nil {
		tools = []WebMCPTool{}
	}
	return tools, nil
}

// OnToolsAdded calls the listener when the page registers new WebMCP tools.
//
// This build polls once a second rather than subscribing: the driver has no
// registration event to hook, and a listener that fires a second late is worth
// more than one that never fires. Tools already registered when you subscribe are
// not replayed.
func (p *Page) OnToolsAdded(ctx context.Context, listener func([]WebMCPTool)) (*CDPSubscription, error) {
	return p.watchTools(ctx, listener, true)
}

// OnToolsRemoved calls the listener when WebMCP tools disappear.
func (p *Page) OnToolsRemoved(ctx context.Context, listener func([]WebMCPTool)) (*CDPSubscription, error) {
	return p.watchTools(ctx, listener, false)
}

func (p *Page) watchTools(ctx context.Context, listener func([]WebMCPTool), added bool) (*CDPSubscription, error) {
	if listener == nil {
		return nil, errors.New("watch tools: a listener is required")
	}
	known := map[string]WebMCPTool{}
	if current, err := p.Tools(ctx); err == nil {
		for _, tool := range current {
			known[tool.Name] = tool
		}
	}

	stop := make(chan struct{})
	var once sync.Once
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				current, err := p.Tools(context.Background())
				if err != nil {
					continue
				}
				seen := map[string]bool{}
				changed := make([]WebMCPTool, 0)
				for _, tool := range current {
					seen[tool.Name] = true
					if _, had := known[tool.Name]; !had && added {
						changed = append(changed, tool)
					}
				}
				if !added {
					for name, tool := range known {
						if !seen[name] {
							changed = append(changed, tool)
						}
					}
				}
				known = map[string]WebMCPTool{}
				for _, tool := range current {
					known[tool.Name] = tool
				}
				if len(changed) > 0 {
					listener(changed)
				}
			}
		}
	}()
	return &CDPSubscription{unsubscribe: func() { once.Do(func() { close(stop) }) }}, nil
}
