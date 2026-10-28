package mcphttp

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"openwebhands/contracts"
	"openwebhands/kernel"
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

type testWorkspacePool struct{}

func (testWorkspacePool) For(string) (contracts.Workspace, error) {
	return contracts.NewWorkspace(nil, nil, nil), nil
}
func (testWorkspacePool) Release(string) {}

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

func TestHTTPRequiresTokenBeforeBinding(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:0", "0.0.0.0:0"} {
		p := New(Config{Addr: addr})
		if err := p.Init(context.Background(), kernel.Dependencies{}); err != nil {
			t.Fatal(err)
		}
		err := p.Start(context.Background())
		if err == nil || !strings.Contains(err.Error(), "HTTP authentication is required") {
			t.Errorf("Start(%q) error = %v, want token-required error", addr, err)
		}
		if p.Addr() != "" {
			t.Errorf("rejected listener remained exposed at %s", p.Addr())
		}
	}
}

func TestPartialTLSConfigurationRefused(t *testing.T) {
	p := New(Config{Token: "s3cret", TLSCert: "server.crt"})
	if err := p.Init(context.Background(), kernel.Dependencies{}); err != nil {
		t.Fatal(err)
	}
	err := p.Start(context.Background())
	if err == nil || !strings.Contains(err.Error(), "both TLS certificate and key") {
		t.Fatalf("partial TLS Start error = %v, want configuration error", err)
	}
	if p.Addr() != "" {
		t.Fatalf("listener opened with incomplete TLS config at %s", p.Addr())
	}
}

func TestMCPBodyLimitRejectsOversizedRequest(t *testing.T) {
	_, base := startTestServer(t, Config{Token: "s3cret"})
	body := bytes.NewReader(bytes.Repeat([]byte("x"), maxMCPRequestBytes+1))
	req, err := http.NewRequest(http.MethodPost, base+"/mcp", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer s3cret")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized MCP request status = %d, want 413", resp.StatusCode)
	}
}

func TestHTTPDefaultBindIsLoopback(t *testing.T) {
	if got := New(Config{}).cfg.Addr; got != "127.0.0.1:8080" {
		t.Fatalf("default address = %q, want 127.0.0.1:8080", got)
	}
}

func TestAuthenticatedWildcardBindWorks(t *testing.T) {
	p := New(Config{Addr: "0.0.0.0:0", Token: "strong-test-token"})
	if err := p.Init(context.Background(), kernel.Dependencies{}); err != nil {
		t.Fatal(err)
	}
	if err := p.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Stop(context.Background()) })
	_, port, err := net.SplitHostPort(p.Addr())
	if err != nil {
		t.Fatal(err)
	}
	resp := postMCP(t, "http://127.0.0.1:"+port, "strong-test-token")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("authenticated wildcard listener returned %d", resp.StatusCode)
	}
}

func TestLiveViewCannotSelectAnotherTenant(t *testing.T) {
	_, base := startTestServer(t, Config{Tokens: map[string]string{"token-a": "team-a", "token-b": "team-b"}})
	resp, err := http.Get(base + "/live?token=token-b&session=team-a")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-tenant live view status = %d, want 403", resp.StatusCode)
	}
}

func TestChallengeRoutesAreTenantScoped(t *testing.T) {
	contracts.PostAsk(contracts.Ask{ID: "scope-ask-a", Owner: "team-a", Kind: "code", Detail: "A's code", Field: "Code", Image: []byte("private-image")})
	t.Cleanup(func() { contracts.ClearAskFor("team-a") })
	_, base := startTestServer(t, Config{Tokens: map[string]string{"token-a": "team-a", "token-b": "team-b"}})

	resp, err := http.Get(base + "/ask?token=token-b")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || strings.Contains(string(body), "scope-ask-a") || strings.Contains(string(body), "A's code") {
		t.Fatalf("team-b ask response leaked team-a data: status=%d body=%s", resp.StatusCode, body)
	}

	resp, err = http.Get(base + "/ask.png?token=token-b")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("team-b ask image status = %d, want 404", resp.StatusCode)
	}

	req, err := http.NewRequest(http.MethodPost, base+"/answer?token=token-b", strings.NewReader(`{"id":"scope-ask-a","value":"wrong"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("team-b answer status = %d, want 404", resp.StatusCode)
	}
	if _, ok := contracts.TakeAnswerFor("team-a", "scope-ask-a"); ok {
		t.Fatal("unauthorized team-b answer was queued for team-a")
	}
}

func TestReplayFramesAreTenantScoped(t *testing.T) {
	p := New(Config{Record: true, Tokens: map[string]string{"token-a": "team-a", "token-b": "team-b"}})
	a := p.recorderFor("team-a", nil)
	b := p.recorderFor("team-b", nil)
	if a == nil || b == nil || a == b || a.dir == b.dir {
		t.Fatal("recorders must be distinct per tenant")
	}
	t.Cleanup(func() { _ = p.Stop(context.Background()) })
	a.mu.Lock()
	a.frames = []frame{{N: 7, At: "00:00:07", Secs: 7}}
	a.mu.Unlock()
	handler := p.withAuth(http.HandlerFunc(p.handleReplay))
	for _, tc := range []struct {
		token string
		want  string
	}{{"token-a", `"n":7`}, {"token-b", `[]`}} {
		req := httptest.NewRequest(http.MethodGet, "/replay/frames.json?token="+tc.token, nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), tc.want) {
			t.Errorf("token %s replay response = %d %s; want containing %q", tc.token, rr.Code, rr.Body.String(), tc.want)
		}
	}
}

func TestEventStreamFiltersOtherTenants(t *testing.T) {
	bus := kernel.NewBus()
	p, base := startTestServer(t, Config{Tokens: map[string]string{"token-a": "team-a"}})
	p.deps.Bus = bus
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer token-a")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("event stream status = %d", resp.StatusCode)
	}
	reader := bufio.NewReader(resp.Body)
	for i := 0; i < 2; i++ {
		if _, err := reader.ReadString('\n'); err != nil {
			t.Fatal(err)
		}
	}
	bus.Publish("navigate.after", contracts.Event{Topic: "navigate.after", Payload: map[string]any{"client": "team-b", "url": "https://private.example/"}})
	bus.Publish("navigate.after", contracts.Event{Topic: "navigate.after", Payload: map[string]any{"client": "team-a", "url": "https://team-a.example/"}})
	var data string
	for data == "" {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("reading event stream: %v", err)
		}
		if strings.HasPrefix(line, "data: ") {
			data = line
		}
	}
	if !strings.Contains(data, "team-a") || strings.Contains(data, "team-b") || strings.Contains(data, "private.example") {
		t.Fatalf("team-a event stream leaked or omitted tenant data: %s", data)
	}
}

// postJSON sends a JSON-RPC body with optional token and session.
func postJSON(t *testing.T, url, token, session, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url+"/mcp", bytes.NewReader([]byte(body)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if session != "" {
		req.Header.Set("Mcp-Session-Id", session)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

// TestTenantReachesTheToolHandler is the one that matters for multi-tenancy: the
// token is resolved to a tenant at the edge, and that tenant must arrive at the
// tool handler so the audit log and the workspace can be attributed to it.
func TestTenantReachesTheToolHandler(t *testing.T) {
	bus := kernel.NewBus()
	events := make(chan contracts.Event, 8)
	bus.Subscribe("tool.call", func(e contracts.Event) { events <- e })

	p := New(Config{Addr: "127.0.0.1:0", Tokens: map[string]string{"tok-a": "team-a"}})
	if err := p.Init(context.Background(), kernel.Dependencies{Bus: bus, Workspaces: testWorkspacePool{}}); err != nil {
		t.Fatal(err)
	}
	if err := p.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Stop(context.Background()) })
	base := "http://" + p.Addr()

	// Initialize, then call a tool that fails fast (no browser is attached) —
	// the middleware still fires, which is all we need to observe.
	resp := postJSON(t, base, "tok-a", "", initBody)
	session := resp.Header.Get("Mcp-Session-Id")
	resp.Body.Close()
	if session == "" {
		t.Fatal("no session id from initialize")
	}

	call := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"browser_navigate","arguments":{"url":""}}}`
	resp = postJSON(t, base, "tok-a", session, call)
	resp.Body.Close()

	select {
	case e := <-events:
		if got := e.Payload["client"]; got != "team-a" {
			t.Errorf("tool.call client = %v, want team-a", got)
		}
		if got := e.Payload["tool"]; got != "browser_navigate" {
			t.Errorf("tool.call tool = %v, want browser_navigate", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no tool.call event reached the bus")
	}
}

type authCaptureTransport struct {
	token      string
	base       http.RoundTripper
	mu         sync.Mutex
	sessionIDs []string
}

func (rt *authCaptureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header = req.Header.Clone()
	if rt.token != "" {
		clone.Header.Set("Authorization", "Bearer "+rt.token)
	}
	resp, err := rt.base.RoundTrip(clone)
	if resp != nil {
		rt.mu.Lock()
		rt.sessionIDs = append(rt.sessionIDs, resp.Header.Get("Mcp-Session-Id"))
		rt.mu.Unlock()
	}
	return resp, err
}

func TestModernHTTPProtocolIsStatelessAndTenantScoped(t *testing.T) {
	bus := kernel.NewBus()
	events := make(chan contracts.Event, 4)
	bus.Subscribe("tool.call", func(e contracts.Event) { events <- e })
	p := New(Config{Addr: "127.0.0.1:0", Tokens: map[string]string{"tok-a": "team-a"}})
	if err := p.Init(context.Background(), kernel.Dependencies{Bus: bus, Workspaces: testWorkspacePool{}}); err != nil {
		t.Fatal(err)
	}
	if err := p.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Stop(context.Background()) })

	transportCapture := &authCaptureTransport{token: "tok-a", base: http.DefaultTransport}
	transport := &mcpsdk.StreamableClientTransport{
		Endpoint:             "http://" + p.ln.Addr().String() + "/mcp",
		HTTPClient:           &http.Client{Transport: transportCapture},
		DisableStandaloneSSE: true,
	}
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test", Version: "1"}, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	session, err := client.Connect(ctx, transport, &mcpsdk.ClientSessionOptions{ProtocolVersion: statelessProtocolVersion})
	if err != nil {
		t.Fatalf("connect with protocol %s: %v", statelessProtocolVersion, err)
	}
	defer session.Close()

	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("modern tools/list: %v", err)
	}
	if len(tools.Tools) == 0 {
		t.Fatal("modern tools/list returned no tools")
	}
	_, err = session.CallTool(ctx, &mcpsdk.CallToolParams{
		Name:      "browser_navigate",
		Arguments: map[string]any{"url": ""},
	})
	if err == nil {
		t.Fatal("modern tools/call with an empty URL unexpectedly succeeded")
	}
	select {
	case e := <-events:
		if got := e.Payload["client"]; got != "team-a" {
			t.Fatalf("modern tool.call client = %v, want team-a", got)
		}
	case <-ctx.Done():
		t.Fatal("modern tool call did not reach the tenant-scoped handler")
	}

	transportCapture.mu.Lock()
	defer transportCapture.mu.Unlock()
	if len(transportCapture.sessionIDs) < 2 {
		t.Fatalf("captured only %d modern HTTP responses", len(transportCapture.sessionIDs))
	}
	for i, id := range transportCapture.sessionIDs {
		if id != "" {
			t.Errorf("modern response %d exposed MCP session id %q", i, id)
		}
	}
}

func TestModernHTTPProtocolStillRequiresBearerAuth(t *testing.T) {
	_, base := startTestServer(t, Config{Token: "s3cret"})
	body := `{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":"test","version":"1"},"io.modelcontextprotocol/clientCapabilities":{}}}}`
	req, err := http.NewRequest(http.MethodPost, base+"/mcp", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("MCP-Protocol-Version", statelessProtocolVersion)
	req.Header.Set("MCP-Method", "server/discover")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated modern request status = %d, want 401", resp.StatusCode)
	}
	if resp.Header.Get("WWW-Authenticate") == "" {
		t.Fatal("unauthenticated modern request omitted WWW-Authenticate")
	}
}
