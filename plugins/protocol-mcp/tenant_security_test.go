package mcp

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	mcpSDK "github.com/modelcontextprotocol/go-sdk/mcp"
	"openwebhands/contracts"
	"openwebhands/kernel"
)

type failingWorkspacePool struct{}

func (failingWorkspacePool) For(string) (contracts.Workspace, error) {
	return nil, errors.New("workspace limit reached")
}
func (failingWorkspacePool) Release(string) {}

type nilWorkspacePool struct{}

func (nilWorkspacePool) For(string) (contracts.Workspace, error) { return nil, nil }
func (nilWorkspacePool) Release(string)                          {}

func TestWorkspaceLimitFailureStopsToolCall(t *testing.T) {
	p := &MCPProtocol{workspaces: failingWorkspacePool{}}
	called := false
	next := mcpSDK.MethodHandler(func(context.Context, string, mcpSDK.Request) (mcpSDK.Result, error) {
		called = true
		return nil, nil
	})
	wrapped := p.contextMiddleware(next)
	_, err := wrapped(contracts.WithClientID(context.Background(), "team-a"), "tools/call", nil)
	if err == nil || !strings.Contains(err.Error(), "workspace unavailable") {
		t.Fatalf("workspace failure = %v, want fail-closed error", err)
	}
	if called {
		t.Fatal("tool handler ran after workspace allocation failed")
	}
}

func TestMissingWorkspacePoolStopsTenantToolCall(t *testing.T) {
	p := &MCPProtocol{}
	called := false
	next := mcpSDK.MethodHandler(func(context.Context, string, mcpSDK.Request) (mcpSDK.Result, error) {
		called = true
		return nil, nil
	})
	_, err := p.contextMiddleware(next)(contracts.WithClientID(context.Background(), "team-a"), "tools/call", nil)
	if err == nil || !strings.Contains(err.Error(), "workspace pool is not configured") {
		t.Fatalf("missing pool error = %v, want fail-closed error", err)
	}
	if called {
		t.Fatal("tool handler ran with a tenant but no workspace pool")
	}
}

func TestNilWorkspaceStopsTenantToolCall(t *testing.T) {
	p := &MCPProtocol{workspaces: nilWorkspacePool{}}
	called := false
	next := mcpSDK.MethodHandler(func(context.Context, string, mcpSDK.Request) (mcpSDK.Result, error) {
		called = true
		return nil, nil
	})
	_, err := p.contextMiddleware(next)(contracts.WithClientID(context.Background(), "team-a"), "tools/call", nil)
	if err == nil || !strings.Contains(err.Error(), "workspace pool returned nil") {
		t.Fatalf("nil workspace error = %v, want fail-closed error", err)
	}
	if called {
		t.Fatal("tool handler ran after the pool returned a nil workspace")
	}
}

func TestPublishTagsEventWithTenant(t *testing.T) {
	bus := kernel.NewBus()
	events := make(chan contracts.Event, 1)
	unsubscribe := bus.Subscribe("navigate.after", func(e contracts.Event) { events <- e })
	defer unsubscribe()
	p := &MCPProtocol{bus: bus}
	p.publish(contracts.WithClientID(context.Background(), "team-a"), "navigate.after", map[string]any{"url": "https://example.test"})

	select {
	case e := <-events:
		if got := e.Payload["client"]; got != "team-a" {
			t.Fatalf("event client = %v, want team-a", got)
		}
		if got := e.Payload["url"]; got != "https://example.test" {
			t.Fatalf("event URL = %v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("tenant event was not published")
	}
}
