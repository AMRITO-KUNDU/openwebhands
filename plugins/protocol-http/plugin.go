// Package mcphttp serves the agentbrowser tool surface over MCP Streamable HTTP,
// so many agents can share one browser daemon instead of each spawning its own
// stdio process. The tools are identical to the stdio transport's — they are
// built once, in the MCP plugin, and served here.
//
// This is the deployment surface, so it carries what an operator needs: bearer
// authentication, TLS, health and readiness endpoints, request timeouts, a
// request id on every call, and a graceful shutdown that drains in-flight work.
package mcphttp

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"agentbrowser/contracts"
	"agentbrowser/kernel"
	mcp "agentbrowser/plugins/protocol-mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Config configures the HTTP transport.
type Config struct {
	// Addr is the listen address, e.g. ":8080".
	Addr string
	// Path is the MCP endpoint path (default "/mcp").
	Path string
	// Token, if set, is required as `Authorization: Bearer <token>` on every
	// request except the health endpoints. Leave it empty only for local use.
	Token string
	// TLSCert and TLSKey, if both set, serve HTTPS instead of HTTP.
	TLSCert string
	TLSKey  string
	// AllowLocalhost disables mcp-go's localhost/DNS-rebinding protection.
	// Turn it on when the server sits behind a reverse proxy or ingress that
	// rewrites the Host header — otherwise requests are rejected with 403.
	AllowLocalhost bool
	// IdleTTL expires an idle MCP session.
	IdleTTL time.Duration
	// ShutdownTimeout bounds the graceful drain.
	ShutdownTimeout time.Duration
}

func (c *Config) withDefaults() {
	if c.Addr == "" {
		c.Addr = ":8080"
	}
	if c.Path == "" {
		c.Path = "/mcp"
	}
	if c.IdleTTL <= 0 {
		c.IdleTTL = 30 * time.Minute
	}
	if c.ShutdownTimeout <= 0 {
		c.ShutdownTimeout = 20 * time.Second
	}
}

// Protocol implements kernel.Plugin.
type Protocol struct {
	cfg     Config
	deps    kernel.Dependencies
	http    *http.Server
	ln      net.Listener
	started time.Time
}

// New creates an HTTP transport. The zero Config listens on ":8080" at "/mcp"
// with no authentication — set Token and TLS for anything reachable.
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
	mcpServer, err := mcp.BuildServer(h.deps)
	if err != nil {
		return err
	}
	handler := server.NewStreamableHTTPServer(mcpServer,
		server.WithEndpointPath(h.cfg.Path),
		server.WithDisableLocalhostProtection(h.cfg.AllowLocalhost),
		server.WithSessionIdleTTL(h.cfg.IdleTTL),
	)

	mux := http.NewServeMux()
	mux.Handle(h.cfg.Path, handler)
	mux.HandleFunc("/healthz", h.handleHealth)
	mux.HandleFunc("/readyz", h.handleReady)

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

	go func() {
		var err error
		if h.cfg.TLSCert != "" && h.cfg.TLSKey != "" {
			err = h.http.ServeTLS(ln, h.cfg.TLSCert, h.cfg.TLSKey)
		} else {
			err = h.http.Serve(ln)
		}
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(os.Stderr, "agentbrowser http: serve: %v\n", err)
		}
	}()
	return nil
}

// Stop drains in-flight requests and shuts the listener down.
func (h *Protocol) Stop(ctx context.Context) error {
	if h.http == nil {
		return nil
	}
	sctx, cancel := context.WithTimeout(context.Background(), h.cfg.ShutdownTimeout)
	defer cancel()
	return h.http.Shutdown(sctx)
}

// Addr reports the bound address (useful when Addr was ":0").
func (h *Protocol) Addr() string {
	if h.ln == nil {
		return ""
	}
	return h.ln.Addr().String()
}

// handleHealth is a liveness probe: the process is up and serving.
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

// withAuth requires a bearer token on everything except the health endpoints.
// The comparison is constant-time so a token cannot be probed by timing.
func (h *Protocol) withAuth(next http.Handler) http.Handler {
	if h.cfg.Token == "" {
		return next
	}
	want := []byte("Bearer " + h.cfg.Token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/healthz", "/readyz":
			next.ServeHTTP(w, r)
			return
		}
		got := []byte(r.Header.Get("Authorization"))
		if subtle.ConstantTimeCompare(got, want) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="agentbrowser"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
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
