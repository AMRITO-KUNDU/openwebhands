// Package mcphttp serves the openwebhands tool surface over MCP Streamable HTTP,
// so many agents can share one browser daemon instead of each spawning its own
// stdio process. The tools are identical to the stdio transport's — they are
// built once, in the MCP plugin, and served here.
//
// This is the deployment surface, so it carries what an operator needs: bearer
// authentication, TLS, health and readiness endpoints, request timeouts, a
// request id on every call, and a graceful shutdown that drains in-flight work.
package mcphttp

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"image/png"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"openwebhands/contracts"
	"openwebhands/kernel"
	mcp "openwebhands/plugins/protocol-mcp"
)

const maxMCPRequestBytes = 10 << 20

// Config configures the HTTP transport.
type Config struct {
	// Addr is the listen address, e.g. ":8080".
	Addr string
	// Path is the MCP endpoint path (default "/mcp").
	Path string
	// Token is the single-tenant shorthand: it is required as
	// `Authorization: Bearer <token>` and maps to the tenant "default".
	Token string
	// Tokens maps each bearer token to a tenant id. The tenant names the
	// client in the audit log and keys its workspace, so two tenants never
	// share a browser. Takes precedence over Token.
	Tokens map[string]string
	// TLSCert and TLSKey, if both set, serve HTTPS instead of HTTP.
	TLSCert string
	TLSKey  string
	// AllowLocalhost disables mcp-go's localhost/DNS-rebinding protection.
	// Turn it on when the server sits behind a reverse proxy or ingress that
	// rewrites the Host header — otherwise requests are rejected with 403.
	AllowLocalhost bool
	// IdleTTL expires an idle MCP session.
	IdleTTL time.Duration
	// Limits bounds what one tenant may consume. Nil means unbounded.
	Limits contracts.Limits
	// Record keeps a timeline of frames so a session can be replayed at /replay.
	// Off by default: it costs a frame every two seconds and a little disk, and a
	// deployment should choose that rather than discover it.
	Record bool
	// ShutdownTimeout bounds the graceful drain.
	ShutdownTimeout time.Duration
}

func (c *Config) withDefaults() {
	if c.Addr == "" {
		c.Addr = "127.0.0.1:8080"
	}
	if c.Path == "" {
		c.Path = "/mcp"
	}
	if c.IdleTTL <= 0 {
		c.IdleTTL = 30 * time.Minute
	}
	if len(c.Tokens) == 0 && c.Token != "" {
		c.Tokens = map[string]string{c.Token: "default"}
	}
	if c.ShutdownTimeout <= 0 {
		c.ShutdownTimeout = 20 * time.Second
	}
}

// Protocol implements kernel.Plugin.
type Protocol struct {
	cfg       Config
	deps      kernel.Dependencies
	recMu     sync.Mutex
	recorders map[string]*recorder
	http      *http.Server
	ln        net.Listener
	started   time.Time
}

// New creates an HTTP transport. The zero Config listens on loopback at "/mcp";
// Start requires at least one configured bearer token on every address.
func New(cfg Config) *Protocol {
	cfg.withDefaults()
	return &Protocol{cfg: cfg}
}

func (h *Protocol) Name() string { return "protocol-http" }

func (h *Protocol) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "protocol-http",
		Version:  "0.2.0",
		Language: "go",
		Entry:    ".",
		Provides: []string{"mcp-http"},
	}
}

func (h *Protocol) Init(ctx context.Context, deps kernel.Dependencies) error {
	h.deps = deps
	return nil
}

// Start builds the shared tool surface, binds the listener, and begins serving.
// It returns once the socket is bound, so a failure to bind is reported here
// rather than in a goroutine.
func (h *Protocol) Start(ctx context.Context) error {
	if len(h.cfg.Tokens) == 0 {
		return fmt.Errorf("HTTP authentication is required; configure OPENWEBHANDS_HTTP_TOKEN or OPENWEBHANDS_TOKENS")
	}
	for token, tenant := range h.cfg.Tokens {
		if token == "" || strings.TrimSpace(tenant) == "" {
			return fmt.Errorf("HTTP token configuration must include a nonempty token and tenant")
		}
	}
	if (h.cfg.TLSCert == "") != (h.cfg.TLSKey == "") {
		return fmt.Errorf("both TLS certificate and key must be configured together")
	}
	mcpServer, err := mcp.BuildServer(h.deps)
	if err != nil {
		return err
	}
	// Keep stateful sessions for existing clients, while routing the 2026-07-28
	// protocol to the SDK's stateless handler. Both paths share the same server
	// and authenticated request context; tenant workspaces remain the source of
	// browser state. The SDK options also enforce the configured host guard,
	// legacy session TTL, and request-size limit.
	handler := newMCPHTTPHandler(mcpServer, h.cfg)

	mux := http.NewServeMux()
	mux.Handle(h.cfg.Path, h.limitMCPBody(handler))
	mux.HandleFunc("/healthz", h.handleHealth)
		mux.HandleFunc("/readyz", h.handleReady)
		mux.HandleFunc("/live", h.handleLive)
		mux.HandleFunc("/takeover", h.handleTakeoverPage)
		mux.HandleFunc("/takeover/state", h.handleTakeoverState)
		mux.HandleFunc("/takeover/start", h.handleTakeoverStart)
		mux.HandleFunc("/takeover/action", h.handleTakeoverAction)
		mux.HandleFunc("/takeover/end", h.handleTakeoverEnd)
		// The ask endpoints are how a person answers the agent. There is one ask and
	// one box, whatever the page wants — a code to scan, a code to type, a
	// challenge, an approval. A person looking at a live view does not care which
	// kind it is, so the page does not make them choose.
	mux.HandleFunc("/ask", h.handleAsk)
	mux.HandleFunc("/ask.png", h.handleAskImage)
	mux.HandleFunc("/answer", h.handleAnswer)
	mux.HandleFunc("/events", h.handleEvents)
	mux.HandleFunc("/replay", h.handleReplay)
	mux.HandleFunc("/replay/", h.handleReplay)
	mux.HandleFunc("/", h.handleHome)

	h.http = &http.Server{
		Handler:           h.withAuth(h.withRequestID(mux)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      5 * time.Minute, // tool calls can be long
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    1 << 20,
		ErrorLog:          nil,
	}

	ln, err := net.Listen("tcp", h.cfg.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", h.cfg.Addr, err)
	}
	h.ln = ln
	h.started = time.Now()
	h.startRecorder()

	go func() {
		var err error
		if h.cfg.TLSCert != "" && h.cfg.TLSKey != "" {
			err = h.http.ServeTLS(ln, h.cfg.TLSCert, h.cfg.TLSKey)
		} else {
			err = h.http.Serve(ln)
		}
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(os.Stderr, "openwebhands http: serve: %v\n", err)
		}
	}()
	return nil
}

func (h *Protocol) limitMCPBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			if r.ContentLength > maxMCPRequestBytes {
				http.Error(w, "MCP request body too large", http.StatusRequestEntityTooLarge)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxMCPRequestBytes)
		}
		next.ServeHTTP(w, r)
	})
}

const statelessProtocolVersion = "2026-07-28"

func newMCPHTTPHandler(server *mcpsdk.Server, cfg Config) http.Handler {
	getServer := func(*http.Request) *mcpsdk.Server { return server }
	legacyOptions := &mcpsdk.StreamableHTTPOptions{
		SessionTimeout:             cfg.IdleTTL,
		DisableLocalhostProtection: cfg.AllowLocalhost,
		MaxRequestBodyBytes:        maxMCPRequestBytes,
	}
	stateful := mcpsdk.NewStreamableHTTPHandler(getServer, legacyOptions)
	modernOptions := *legacyOptions
	modernOptions.Stateless = true
	modernOptions.SessionTimeout = 0
	modernOptions.PropagateRequestCancellation = true
	stateless := mcpsdk.NewStreamableHTTPHandler(getServer, &modernOptions)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Protocol versions are ISO dates, so lexical ordering selects this and
		// later stateless protocol versions while older clients retain sessions.
		if strings.TrimSpace(r.Header.Get("MCP-Protocol-Version")) >= statelessProtocolVersion {
			stateless.ServeHTTP(w, r)
			return
		}
		stateful.ServeHTTP(w, r)
	})
}

// Stop drains in-flight requests and shuts the listener down.
func (h *Protocol) Stop(ctx context.Context) error {
	var err error
	if h.http != nil {
		sctx, cancel := context.WithTimeout(context.Background(), h.cfg.ShutdownTimeout)
		err = h.http.Shutdown(sctx)
		cancel()
	}
	h.recMu.Lock()
	for _, r := range h.recorders {
		r.stopNow()
	}
	h.recMu.Unlock()
	return err
}

// Addr reports the bound address (useful when Addr was ":0").
func (h *Protocol) Addr() string {
	if h.ln == nil {
		return ""
	}
	return h.ln.Addr().String()
}

// handleHealth is a liveness probe: the process is up and serving.

// --- watching it work -------------------------------------------------------
//
// A person will not hand a browser to an agent they cannot see. browser-use
// returns a liveUrl for every session and it is the feature that makes the rest
// believable. This is that, without a cloud: the daemon already owns the browser,
// so it can hand out a view of it.
//
// Frames are PNG from the same Screenshot path everything else uses, re-encoded
// to JPEG because that is what a browser will play in an <img>. Re-encoding costs
// a little CPU per frame and saves adding a second capture path that could drift
// from the one the tools use.

// handleEvents streams what the session is doing, as Server-Sent Events.
//
// A webhook is for a backend. This is for a person watching: a browser tab, a
// terminal, a progress bar. Same events, one connection, no polling — and unlike
// the webhook it is allowed to be slow, because a client that cannot keep up is
// only hurting itself.
func (h *Protocol) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "this server cannot stream", http.StatusInternalServerError)
		return
	}
	bus := h.deps.Bus
	if bus == nil {
		http.Error(w, "no event bus in this build", http.StatusServiceUnavailable)
		return
	}
	events := make(chan contracts.Event, 64)
	tenant := contracts.ClientID(r.Context())
	var unsubscribe []func()
	for _, topic := range []string{"action.after", "navigate.after", "tool.call"} {
		t := topic
		unsubscribe = append(unsubscribe, bus.Subscribe(t, func(e contracts.Event) {
			if tenant != "" {
				client, _ := e.Payload["client"].(string)
				if client != tenant {
					return
				}
			}
			select {
			case events <- e:
			default: // a client that cannot keep up loses events, not the session
			}
		}))
	}
	defer func() {
		for _, cancel := range unsubscribe {
			cancel()
		}
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, ": openwebhands events\n\n")
	flusher.Flush()

	// A comment every 20 seconds, so a proxy does not decide the connection is
	// idle and close it while the session is simply quiet.
	keepalive := time.NewTicker(20 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-keepalive.C:
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case e := <-events:
			body, err := json.Marshal(map[string]any{
				"topic":     e.Topic,
				"timestamp": e.Timestamp.Format(time.RFC3339Nano),
				"source":    e.Source,
				"payload":   e.Payload,
			})
			if err != nil {
				continue
			}
			if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.Topic, body); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

// handleLive streams the current page as MJPEG.
func (h *Protocol) handleLive(w http.ResponseWriter, r *http.Request) {
	tab := h.deps.Tab
	// Authenticated callers can view only their own tenant's browser, and must not
	// fall back to the default tab if workspace lookup fails.
	tenant := contracts.ClientID(r.Context())
	id := r.URL.Query().Get("session")
	if tenant != "" {
		if id != "" && id != tenant {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		id = contracts.TenantWorkspaceKey(tenant)
	}
	if id != "" {
		if h.deps.Workspaces == nil {
			http.Error(w, "workspace unavailable", http.StatusServiceUnavailable)
			return
		}
		ws, err := h.deps.Workspaces.For(id)
		if err != nil || ws == nil || ws.Tab() == nil {
			http.Error(w, "workspace unavailable", http.StatusServiceUnavailable)
			return
		}
		tab = ws.Tab()
	}
	if tab == nil {
		http.Error(w, "no browser session yet — nothing to show", http.StatusServiceUnavailable)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "this server cannot stream", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=frame")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)

	tick := time.NewTicker(400 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
			pngBytes, err := tab.Screenshot(r.Context(), false)
			if err != nil {
				continue // a frame that fails is a frame skipped, not a stream ended
			}
			src, err := png.Decode(bytes.NewReader(pngBytes))
			if err != nil {
				continue
			}
			var buf bytes.Buffer
			if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 70}); err != nil {
				continue
			}
			if _, err := fmt.Fprintf(w, "--frame\r\nContent-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n", buf.Len()); err != nil {
				return
			}
			if _, err := w.Write(buf.Bytes()); err != nil {
				return
			}
			if _, err := w.Write([]byte("\r\n")); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

// handleHome is a small page: the live view, and where everything is.
func (h *Protocol) handleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	token := r.URL.Query().Get("token")
	q := ""
	if token != "" {
		q = "?token=" + url.QueryEscape(token)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>openwebhands</title>
<style>
 body{font:15px system-ui;margin:0;background:#0d1117;color:#e6edf3}
 header{padding:14px 22px;border-bottom:1px solid #21262d;display:flex;gap:14px;align-items:baseline}
 h1{font-size:16px;margin:0;font-weight:600}
 main{display:flex;gap:22px;padding:22px;flex-wrap:wrap}
 .pane{flex:1 1 560px;min-width:320px}
 img{width:100%%;border:1px solid #30363d;border-radius:8px;background:#161b22}
 code{background:#161b22;padding:2px 6px;border-radius:4px;font-size:13px}
 li{margin:7px 0;color:#8b949e}
 a{color:#58a6ff;text-decoration:none}
</style></head><body>
<header><h1>openwebhands</h1><span style="color:#8b949e">a browser for AI agents</span></header>
<main>
  <div class="pane">
    <p style="color:#8b949e">Live view of the browser the agent is driving. This is the real page, not a replay.</p>
    <img src="/live%s" alt="live browser view">
    <div id="ask" style="display:none;margin-top:18px;border:1px solid #30363d;border-radius:8px;padding:14px;background:#161b22">
      <p style="margin:0 0 10px"><strong>The agent is waiting on you</strong></p>
      <img id="askimg" alt="the part of the page that needs you" style="max-width:420px;display:none">
      <p id="askdetail" style="color:#8b949e"></p>
      <form id="askform" style="display:flex;gap:8px;margin:0">
        <input id="askvalue" placeholder="type the answer here" autocomplete="off"
               style="flex:1;padding:10px;border-radius:6px;border:1px solid #30363d;background:#0d1117;color:#e6edf3">
        <button style="padding:10px 16px;border-radius:6px;border:1px solid #30363d;background:#21262d;color:#e6edf3;cursor:pointer">Send</button>
      </form>
      <p id="askdone" style="color:#3fb950;margin:8px 0 0"></p>
    </div>
  </div>
  <div class="pane">
    <p><strong>Endpoints</strong></p>
    <ul>
      <li>MCP <code>/mcp</code> — bearer token required on every address</li>
      <li>Live <code>/live</code> — this stream, MJPEG</li>
      <li>Events <code>/events</code> — what the session is doing, as SSE</li>
      <li>Health <code>/healthz</code> · readiness <code>/readyz</code></li>
    </ul>
    <p><strong>Watch a session</strong></p>
    <p style="color:#8b949e">Open <code>/live?token=&lt;your-token&gt;</code> in a tab while an agent works.</p>
    <p style="color:#8b949e">The live view follows the tenant mapped to the token. The session parameter cannot
       select another tenant's workspace.</p>
    <p><strong>Notes</strong></p>
    <ul>
      <li>A token in a URL can leak through browser history and access logs. Responses suppress referrers, but do not share token URLs.</li>
      <li>No session yet? Nothing to show until the first navigation.</li>
    </ul>
  </div>
</main>
<script>
const Q = location.search;
async function poll() {
  const box = document.getElementById('ask');
  try {
    const a = await (await fetch('/ask' + Q)).json();
    if (!a.pending) { box.style.display = 'none'; return; }
    box.style.display = 'block';
    box.dataset.id = a.id;
    document.getElementById('askdetail').textContent = a.detail || a.kind;
    const img = document.getElementById('askimg');
    if (a.has_image) { img.style.display = 'block'; img.src = '/ask.png' + Q + (Q ? '&' : '?') + 't=' + Date.now(); }
    else { img.style.display = 'none'; }
  } catch (e) {}
}
document.getElementById('askform').addEventListener('submit', async (ev) => {
  ev.preventDefault();
  const box = document.getElementById('ask');
  const value = document.getElementById('askvalue').value;
  if (!box.dataset.id || !value) return;
  await fetch('/answer' + Q, { method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ id: box.dataset.id, value: value }) });
  document.getElementById('askvalue').value = '';
  document.getElementById('askdone').textContent = 'sent — the agent has it';
  setTimeout(poll, 800);
});
setInterval(poll, 1500); poll();
</script>
</body></html>`, q)
}

// handleAsk reports what the agent is waiting on, if anything. It is what the
// live page polls to know whether to show the box.
func (h *Protocol) handleAsk(w http.ResponseWriter, r *http.Request) {
	a, ok := contracts.PendingAskFor(contracts.ClientID(r.Context()))
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"pending": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"pending": true, "id": a.ID, "kind": a.Kind, "detail": a.Detail,
		"field": a.Field, "asked_at": a.AskedAt, "has_image": len(a.Image) > 0,
	})
}

// handleAskImage serves the live crop of the part of the page that needs a
// person. It is the same picture the tool returns, so someone watching the live
// view and someone reading the tool result are looking at the same thing.
func (h *Protocol) handleAskImage(w http.ResponseWriter, r *http.Request) {
	a, ok := contracts.PendingAskFor(contracts.ClientID(r.Context()))
	if !ok || len(a.Image) == 0 {
		http.Error(w, "nothing is being asked", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(a.Image)
}

// handleAnswer takes a person's reply and holds it for the agent.
func (h *Protocol) handleAnswer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST an answer", http.StatusMethodNotAllowed)
		return
	}
	var in struct{ ID, Value string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		http.Error(w, "bad answer", http.StatusBadRequest)
		return
	}
	if in.ID == "" || strings.TrimSpace(in.Value) == "" {
		http.Error(w, "an answer needs an id and a value", http.StatusBadRequest)
		return
	}
	if !contracts.AnswerFor(contracts.ClientID(r.Context()), in.ID, strings.TrimSpace(in.Value)) {
		http.Error(w, "ask not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Protocol) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"uptime": time.Since(h.started).Round(time.Second).String(),
	})
}

// handleReady is a readiness probe. The browser connects lazily, so readiness
// means "able to accept work", not "a browser is attached".
func (h *Protocol) handleReady(w http.ResponseWriter, r *http.Request) {
	if h.ln == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "starting"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ready"})
}

// withAuth requires a bearer token on every non-health route when tokens are
// configured, and stamps the request with the tenant the token belongs to.
func (h *Protocol) withAuth(next http.Handler) http.Handler {
	if len(h.cfg.Tokens) == 0 {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/healthz", "/readyz":
			next.ServeHTTP(w, r)
			return
		}
		// Browser views cannot send Authorization headers from <img> and fetch
		// elements, so their token may be supplied in the query string. Such URLs
		// remain sensitive; responses suppress referrers.
		queryTokenAllowed := (r.Method == http.MethodGet && (r.URL.Path == "/live" || r.URL.Path == "/" || r.URL.Path == "/ask" || r.URL.Path == "/ask.png" || r.URL.Path == "/takeover" || r.URL.Path == "/takeover/state" || r.URL.Path == "/replay" || strings.HasPrefix(r.URL.Path, "/replay/"))) || (r.Method == http.MethodPost && r.URL.Path == "/answer")
		tenant, ok := "", false
		if queryTokenAllowed {
			tenant, ok = h.tenantFor(r.URL.Query().Get("token"))
		}
		if !ok {
			tenant, ok = h.tenantFor(bearerToken(r.Header.Get("Authorization")))
		}
		if ok && h.cfg.Record && h.deps.Workspaces != nil {
			// Film the browser this tenant is using, not the default tab.
			if ws, err := h.deps.Workspaces.For(contracts.TenantWorkspaceKey(tenant)); err == nil && ws != nil {
				if tab := ws.Tab(); tab != nil {
					h.recorderFor(tenant, tab)
				}
			}
		}
		if !ok {
			w.Header().Set("WWW-Authenticate", `Bearer realm="openwebhands"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		// One place to look for a quota, because this is the one place the tenant
		// is known. A refusal says which limit and why, so a caller can act on it
		// rather than retry blindly.
		if h.cfg.Limits != nil {
			if err := h.cfg.Limits.Allow(tenant); err != nil {
				w.Header().Set("Retry-After", "60")
				http.Error(w, err.Error(), http.StatusTooManyRequests)
				return
			}
			defer h.cfg.Limits.Release(tenant)
		}
		// mcp-go copies the request context into the tool handler's context, so
		// the tenant reaches the audit log and the workspace key.
		next.ServeHTTP(w, r.WithContext(contracts.WithClientID(r.Context(), tenant)))
	})
}

// tenantFor resolves a token to its tenant, comparing every candidate so the
// work does not depend on which token matched.
func (h *Protocol) tenantFor(token string) (string, bool) {
	if token == "" {
		return "", false
	}
	var tenant string
	var found bool
	for candidate, name := range h.cfg.Tokens {
		if subtle.ConstantTimeCompare([]byte(token), []byte(candidate)) == 1 {
			tenant, found = name, true
		}
	}
	return tenant, found
}

// bearerToken extracts the token from an Authorization header.
func bearerToken(header string) string {
	const prefix = "Bearer "
	if len(header) > len(prefix) && strings.EqualFold(header[:len(prefix)], prefix) {
		return header[len(prefix):]
	}
	return ""
}

// withRequestID tags every request with an id, echoing a caller-supplied one.
func (h *Protocol) withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = fmt.Sprintf("%d", time.Now().UnixNano())
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
