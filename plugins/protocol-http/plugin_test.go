package mcphttp

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"agentbrowser/kernel"
	mcp "agentbrowser/plugins/protocol-mcp"
	"github.com/mark3labs/mcp-go/server"
)

// TestStreamableHTTPInitialize proves the transport actually serves MCP over
// HTTP: an initialize request gets a 200 and a session id back. No browser is
// involved — the tools are registered but never called.
func TestStreamableHTTPInitialize(t *testing.T) {
	s, err := mcp.BuildServer(kernel.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(server.NewStreamableHTTPServer(s))
	defer ts.Close()

	body := []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`)
	req, err := http.NewRequest(http.MethodPost, ts.URL, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if resp.Header.Get("Mcp-Session-Id") == "" {
		t.Error("expected an Mcp-Session-Id header")
	}
}
