package mcphttp

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"

	"agentbrowser/kernel"
)

// startTestServer brings up the transport on a random port. No browser is
// involved: the tools are registered but never called.
func startTestServer(t *testing.T, cfg Config) (*Protocol, string) {
	t.Helper()
	cfg.Addr = "127.0.0.1:0"
	p := New(cfg)
	if err := p.Init(context.Background(), kernel.Dependencies{}); err != nil {
		t.Fatal(err)
	}
	if err := p.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Stop(context.Background()) })
	return p, "http://" + p.Addr()
}

const initBody = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`

func postMCP(t *testing.T, url, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url+"/mcp", bytes.NewReader([]byte(initBody)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

// TestHealthEndpointsAreOpen: probes must work without credentials.
func TestHealthEndpointsAreOpen(t *testing.T) {
	_, base := startTestServer(t, Config{Token: "s3cret"})

	for _, path := range []string{"/healthz", "/readyz"} {
		resp, err := http.Get(base + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s = %d, want 200 (%s)", path, resp.StatusCode, body)
		}
	}
}

// TestAuthRejectsAndAccepts: no token is refused, the right token is served.
func TestAuthRejectsAndAccepts(t *testing.T) {
	_, base := startTestServer(t, Config{Token: "s3cret"})

	resp := postMCP(t, base, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("without a token: %d, want 401", resp.StatusCode)
	}
	if resp.Header.Get("WWW-Authenticate") == "" {
		t.Error("expected a WWW-Authenticate challenge")
	}

	resp = postMCP(t, base, "wrong")
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("with a wrong token: %d, want 401", resp.StatusCode)
	}

	resp = postMCP(t, base, "s3cret")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("with the right token: %d, want 200", resp.StatusCode)
	}
	if resp.Header.Get("Mcp-Session-Id") == "" {
		t.Error("expected an Mcp-Session-Id header")
	}
	if resp.Header.Get("X-Request-Id") == "" {
		t.Error("expected an X-Request-Id header")
	}
}

// TestNoTokenMeansOpen: the dev default still works.
func TestNoTokenMeansOpen(t *testing.T) {
	_, base := startTestServer(t, Config{})
	resp := postMCP(t, base, "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("open server: %d, want 200", resp.StatusCode)
	}
}
