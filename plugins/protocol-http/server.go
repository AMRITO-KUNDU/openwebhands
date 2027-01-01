// Package httpapi serves openwebhands over HTTP.
//
// MCP is for agents that speak the protocol. This is for everything else: a
// process starts once, keeps a browser alive, and any language reaches it with
// curl or a three-line client.
//
//	openwebhands serve &
//	curl -s localhost:7373/v1/goto -d '{"url":"https://example.com"}'
//	curl -s localhost:7373/v1/snapshot
//
// There is nothing to configure first. A call that names no session uses the
// default one, which launches on the first request and stays up; named sessions
// exist for running several browsers side by side, and are the only concept a
// caller has to learn.
//
// Every response is the SDK's own result, marshalled as-is, so a caller reading
// this over HTTP gets the same JSON it would get from Go or from MCP.
package httpapi

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

// DefaultAddr binds the loopback interface, not the world.
//
// The browser this serves carries the caller's logins and cookies. A daemon that
// listens on every interface turns a local tool into a remote one, so the
// default is the only safe address and a wider bind is something a person has to
// ask for by name.
const DefaultAddr = "127.0.0.1:7373"

// Options configure the daemon.
type Options struct {
	// Addr is the listen address. Empty means DefaultAddr.
	Addr string
	// HTTPToken authenticates every route when Start exposes the server.
	HTTPToken string
	// InsecureLocalHTTP explicitly permits anonymous loopback-only compatibility.
	InsecureLocalHTTP bool
	// Headless runs Chrome without a window. Defaults to true, which is what a
	// server wants and what a person debugging wants to turn off.
	Headless bool
	// UserDataDir is the Chrome profile. Setting it keeps logins across restarts.
	UserDataDir string
	// ExecutablePath is the Chrome or Chromium to launch. Empty finds one on PATH.
	ExecutablePath string
	// Args are extra Chrome flags, e.g. ["no-sandbox"] in a container.
	Args               []string
	ProxyServer        string
	DOMSettleTimeoutMS int
	// AllowCode decides whether /v1/run may execute a script. The simple actions
	// (click, fill, select, press, ...) are always allowed; this is the switch for
	// the one capability that can do more than the page offers.
	AllowCode bool
	// CLIExtras enables native local CLI-only commands behind the CLI bearer guard.
	CLIExtras bool
	// CLIOnlyCDP is an explicitly supplied local endpoint; never accepted from HTTP requests.
	CLIOnlyCDP    string
	EnginePlugins openwebhands.EnginePlugins
	// Logf receives one line per lifecycle event. Empty writes to stderr via log.
	Logf func(string, ...any)
}

// Server is the HTTP daemon.
type Server struct {
	opts Options
	logf func(string, ...any)

	mu       sync.Mutex
	sessions map[string]*session
	http     *http.Server
}

// New builds a server. Nothing is launched until the first request or Start.
func New(options Options) *Server {
	if options.Addr == "" {
		options.Addr = DefaultAddr
	}
	logf := options.Logf
	if logf == nil {
		logf = log.Printf
	}
	return &Server{opts: options, logf: logf, sessions: map[string]*session{}}
}

// Addr reports the address the server is listening on, which is the configured
// one except when it was asked to pick a port.
func (s *Server) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.http != nil {
		return s.http.Addr
	}
	return s.opts.Addr
}

// Start serves until ctx is cancelled.
func (s *Server) Start(ctx context.Context) error {
	if err := s.validateNetworkAuth(); err != nil {
		return err
	}
	listener, err := net.Listen("tcp", s.opts.Addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", s.opts.Addr, err)
	}

	defer listener.Close()
	if !isLoopback(listener) {
		return fmt.Errorf("HTTP serve requires a loopback address; use an authenticated TLS reverse proxy or SSH tunnel for remote access")
	}
	server := &http.Server{
		Addr:              listener.Addr().String(),
		Handler:           s.networkHandler(),
		ReadHeaderTimeout: 10 * time.Second,
		// No write timeout: a snapshot of a large page and a screenshot of a long
		// one are both legitimately slow, and cutting them off mid-body would look
		// like a browser failure.
	}
	s.mu.Lock()
	s.http = server
	s.mu.Unlock()

	s.logf("%s %s — http on http://%s (code mode: %t)", "openwebhands", openwebhands.Version, listener.Addr(), s.opts.AllowCode)
	if s.opts.InsecureLocalHTTP {
		s.logf("warning: anonymous HTTP compatibility mode; any local process can control this browser")
	}

	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
	}()

	err = server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	s.closeAll()
	return err
}

// Start is the public network entry point. Handler is intentionally transport-
// agnostic for embedding: the CLI daemon puts its own bearer guard around it.
func (s *Server) validateNetworkAuth() error {
	if s.opts.InsecureLocalHTTP {
		if s.opts.HTTPToken != "" {
			return fmt.Errorf("choose a token or explicit insecure local mode, not both")
		}
		return nil
	}
	if len(s.opts.HTTPToken) < 32 || strings.IndexFunc(s.opts.HTTPToken, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
		return fmt.Errorf("set OPENWEBHANDS_HTTP_TOKEN to a random token of at least 32 printable non-space ASCII characters, or explicitly use --insecure-local-http")
	}
	return nil
}

func (s *Server) networkHandler() http.Handler {
	next := s.Handler()
	if s.opts.InsecureLocalHTTP {
		return next
	}
	want := []byte("Bearer " + s.opts.HTTPToken)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "HTTP bearer authentication required", "code": http.StatusUnauthorized})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Close stops the listener and every browser it started.
func (s *Server) Close(ctx context.Context) error {
	s.mu.Lock()
	server := s.http
	s.mu.Unlock()

	var first error
	if server != nil {
		if err := server.Shutdown(ctx); err != nil {
			first = err
		}
	}
	if err := s.closeAll(); err != nil && first == nil {
		first = err
	}
	return first
}

// closeAll shuts every session down, reporting the first error and closing the
// rest anyway: one browser that will not exit must not keep the others alive.
func (s *Server) closeAll() error {
	s.mu.Lock()
	sessions := make([]*session, 0, len(s.sessions))
	for _, item := range s.sessions {
		sessions = append(sessions, item)
	}
	s.sessions = map[string]*session{}
	s.mu.Unlock()

	var first error
	for _, item := range sessions {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		if err := item.close(ctx); err != nil && first == nil {
			first = err
		}
		cancel()
	}
	return first
}

// session returns a named session, creating it on first use when create is true.
//
// The lock is held across the launch on purpose. Launching Chrome takes a second
// or two, and two requests arriving together would otherwise both decide the
// default session does not exist yet and start two browsers.
func (s *Server) session(name string, create bool) (*session, error) {
	return s.sessionContext(context.Background(), name, create)
}

func (s *Server) sessionContext(parent context.Context, name string, create bool) (*session, error) {
	if name == "" {
		name = DefaultSession
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.sessions[name]; ok {
		return existing, nil
	}
	if !create {
		return nil, fmt.Errorf("%w: no session named %q", errNotFound, name)
	}
	startBudget := 60 * time.Second
	if s.opts.CLIOnlyCDP != "" {
		startBudget = 35 * time.Second
	}
	ctx, cancel := context.WithTimeout(parent, startBudget)
	defer cancel()
	created, err := newSession(ctx, name, s.opts)
	if err != nil {
		return nil, err
	}
	s.sessions[name] = created
	s.logf("session %q: browser up", name)
	return created, nil
}

// drop closes and forgets one session.
func (s *Server) drop(ctx context.Context, name string) error {
	if name == "" {
		name = DefaultSession
	}
	s.mu.Lock()
	existing, ok := s.sessions[name]
	delete(s.sessions, name)
	s.mu.Unlock()
	if !ok {
		return fmt.Errorf("%w: no session named %q", errNotFound, name)
	}
	return existing.close(ctx)
}

// isLoopback reports whether a listener is bound to an address only this machine
// can reach.
func isLoopback(listener net.Listener) bool {
	addr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		return false
	}
	return addr.IP.IsLoopback()
}
