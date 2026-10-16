package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"agentbrowser/contracts"
	"agentbrowser/kernel"
	browser "agentbrowser/plugins/browser-lightpanda"
	dispatcher "agentbrowser/plugins/dispatcher-default"
	mapper "agentbrowser/plugins/mapper-zerodom"
	events "agentbrowser/plugins/observer-events"
	metrics "agentbrowser/plugins/observer-metrics"
	observer "agentbrowser/plugins/observer-network"
	mcphttp "agentbrowser/plugins/protocol-http"
	mcp "agentbrowser/plugins/protocol-mcp"
	socket "agentbrowser/plugins/protocol-socket"
	session "agentbrowser/plugins/session-state"
)

// Version is overridden at build time via -ldflags "-X main.Version=...".
var Version = "dev"

// Config holds the application configuration. Precedence:
// built-in defaults < config file < environment variables.
type Config struct {
	BrowserMode string
	CDPURL      string
	PinchTabURL string
	Headless    bool
	MetricsPort int
	// Mode is "attach" (default) or "launch".
	Mode string
	// Proxy and UserAgent are optional; Proxy needs launch mode.
	Proxy     string
	UserAgent string

	// Deployment limits.
	// MaxWorkspaces caps concurrent clients (0 = unlimited).
	MaxWorkspaces int
	// WorkspaceIdleMinutes frees a client's tab after this much inactivity.
	WorkspaceIdleMinutes int

	// HTTP transport (agentbrowser mcp-http). Prefer the environment for the
	// token and keys so they do not appear in `ps`.
	HTTPToken      string
	TLSCert        string
	TLSKey         string
	AllowLocalhost bool
}

func defaults() Config {
	return Config{
		BrowserMode: "lightpanda",
		CDPURL:      "ws://127.0.0.1:9222",
		PinchTabURL: "http://127.0.0.1:8080",
		Headless:    true,
		MetricsPort: 9090,
		Mode:        "attach",

		MaxWorkspaces:        0,
		WorkspaceIdleMinutes: 30,
	}
}

func (c *Config) applyFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-") {
			continue
		}
		if line[0] == ' ' || line[0] == '\t' {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
		switch key {
		case "browser_mode":
			c.BrowserMode = val
		case "cdp_url":
			c.CDPURL = val
		case "pinchtab_url":
			c.PinchTabURL = val
		case "headless":
			c.Headless = val == "true"
		case "metrics_port":
			if n, err := strconv.Atoi(val); err == nil {
				c.MetricsPort = n
			}
		case "mode":
			c.Mode = val
		case "proxy":
			c.Proxy = val
		case "user_agent":
			c.UserAgent = val
		case "max_workspaces":
			if n, err := strconv.Atoi(val); err == nil {
				c.MaxWorkspaces = n
			}
		case "workspace_idle_minutes":
			if n, err := strconv.Atoi(val); err == nil {
				c.WorkspaceIdleMinutes = n
			}
		case "http_token":
			c.HTTPToken = val
		case "tls_cert":
			c.TLSCert = val
		case "tls_key":
			c.TLSKey = val
		case "allow_localhost":
			c.AllowLocalhost = val == "true"
		}
	}
}

func (c *Config) applyEnv() {
	if v := os.Getenv("BROWSER_MODE"); v != "" {
		c.BrowserMode = v
	}
	if v := os.Getenv("CDP_URL"); v != "" {
		c.CDPURL = v
	}
	if v := os.Getenv("PINCHTAB_URL"); v != "" {
		c.PinchTabURL = v
	}
	if v := os.Getenv("HEADLESS"); v != "" {
		c.Headless = v == "true"
	}
	if v := os.Getenv("METRICS_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.MetricsPort = n
		}
	}
	if v := os.Getenv("BROWSER_LAUNCH_MODE"); v != "" {
		c.Mode = v
	}
	if v := os.Getenv("PROXY_URL"); v != "" {
		c.Proxy = v
	}
	if v := os.Getenv("USER_AGENT"); v != "" {
		c.UserAgent = v
	}
	if v := os.Getenv("AGENTBROWSER_MAX_WORKSPACES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.MaxWorkspaces = n
		}
	}
	if v := os.Getenv("AGENTBROWSER_WORKSPACE_IDLE_MINUTES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.WorkspaceIdleMinutes = n
		}
	}
	if v := os.Getenv("AGENTBROWSER_HTTP_TOKEN"); v != "" {
		c.HTTPToken = v
	}
	if v := os.Getenv("AGENTBROWSER_TLS_CERT"); v != "" {
		c.TLSCert = v
	}
	if v := os.Getenv("AGENTBROWSER_TLS_KEY"); v != "" {
		c.TLSKey = v
	}
	if v := os.Getenv("AGENTBROWSER_ALLOW_LOCALHOST"); v != "" {
		c.AllowLocalhost = v == "true"
	}
}

func loadConfig(path string) Config {
	cfg := defaults()
	if path == "" {
		path = "config.yaml"
	}
	cfg.applyFile(path)
	cfg.applyEnv()
	return cfg
}

func main() {
	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "serve":
			runServe(args[1:])
			return
		case "mcp-http":
			runMCPHTTP(args[1:])
			return
		case "healthcheck":
			runHealthcheck(args[1:])
			return
		case "help", "-h", "--help":
			printHelp()
			return
		case "version":
			fmt.Printf("agentbrowser %s\n", Version)
			return
		case "run":
			runRecipeCmd(args[1:])
			return
		case "bench":
			runBenchCmd(args[1:])
			return
		case "ask":
			runAsk(args[1:])
			return
		}
		if clientVerbs[args[0]] {
			runClient(args)
			return
		}
	}
	runMCP()
}

// newDispatcher wires the action plugins to a mapper's handle map.
func newDispatcher(m *mapper.ZeroDOMMapper) *dispatcher.Dispatcher {
	return dispatcher.New(m.HandleMap, m)
}

// workspace is one client's isolated tab + mapper + dispatcher.
type workspace struct {
	tab        contracts.Tab
	mapper     contracts.PageMapper
	dispatcher contracts.ActionDispatcher
	lastUsed   time.Time
}

func (w *workspace) Tab() contracts.Tab                     { return w.tab }
func (w *workspace) SetTab(t contracts.Tab)                 { w.tab = t }
func (w *workspace) Mapper() contracts.PageMapper           { return w.mapper }
func (w *workspace) Dispatcher() contracts.ActionDispatcher { return w.dispatcher }

// workspacePool builds one workspace per client id, so clients sharing a daemon
// keep their own page and their own refs.
type workspacePool struct {
	browser     *browser.LightpandaBrowser
	pinchTabURL string
	max         int
	mu          sync.Mutex
	byClient    map[string]*workspace
}

func newWorkspacePool(b *browser.LightpandaBrowser, pinchTabURL string, max int) *workspacePool {
	return &workspacePool{browser: b, pinchTabURL: pinchTabURL, max: max, byClient: map[string]*workspace{}}
}

func (p *workspacePool) For(clientID string) (contracts.Workspace, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if w, ok := p.byClient[clientID]; ok {
		w.lastUsed = time.Now()
		return w, nil
	}
	if p.max > 0 && len(p.byClient) >= p.max {
		return nil, fmt.Errorf("workspace limit reached (%d) — release clients or raise AGENTBROWSER_MAX_WORKSPACES", p.max)
	}
	tab, err := p.browser.NewTab(context.Background())
	if err != nil {
		return nil, err
	}
	m := mapper.NewZeroDOMMapper(p.pinchTabURL)
	w := &workspace{tab: tab, mapper: m, dispatcher: newDispatcher(m), lastUsed: time.Now()}
	p.byClient[clientID] = w
	return w, nil
}

// Release frees a client's workspace and closes its tab.
func (p *workspacePool) Release(clientID string) {
	p.mu.Lock()
	w, ok := p.byClient[clientID]
	delete(p.byClient, clientID)
	p.mu.Unlock()
	if ok {
		p.closeWorkspace(w)
	}
}

// Reap closes workspaces idle for longer than idleFor and returns how many it
// released. Without it a long-running daemon leaks a tab and a mapper for every
// client that ever connected — the failure that only shows up in production.
func (p *workspacePool) Reap(idleFor time.Duration) int {
	if idleFor <= 0 {
		return 0
	}
	p.mu.Lock()
	var stale []*workspace
	now := time.Now()
	for id, w := range p.byClient {
		if now.Sub(w.lastUsed) > idleFor {
			stale = append(stale, w)
			delete(p.byClient, id)
		}
	}
	p.mu.Unlock()
	for _, w := range stale {
		p.closeWorkspace(w)
	}
	return len(stale)
}

// Len reports how many workspaces are live.
func (p *workspacePool) Len() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.byClient)
}

func (p *workspacePool) closeWorkspace(w *workspace) {
	if w == nil || w.tab == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = p.browser.CloseTab(ctx, w.tab.ID())
}

// bootstrap builds the browser, mapper, dispatcher and the session/observer
// plugins, returning the dependency set every protocol plugin consumes.
func bootstrap(ctx context.Context, cfg Config) (kernel.Dependencies, *kernel.Registry, func()) {
	bus := kernel.NewBus()

	browserInst := browser.NewLightpandaBrowser(cfg.CDPURL)
	if err := browserInst.Launch(ctx, contracts.LaunchConfig{
		Headless:  cfg.Headless,
		Mode:      cfg.Mode,
		Proxy:     cfg.Proxy,
		UserAgent: cfg.UserAgent,
	}); err != nil {
		log.Fatalf("failed to configure browser: %v", err)
	}
	pool := newWorkspacePool(browserInst, cfg.PinchTabURL, cfg.MaxWorkspaces)
	tab, err := browserInst.NewTab(ctx)
	if err != nil {
		log.Fatalf("failed to create tab: %v", err)
	}

	mapperInst := mapper.NewZeroDOMMapper(cfg.PinchTabURL)
	dispatcher := newDispatcher(mapperInst)

	deps := kernel.Dependencies{
		Browser:    browserInst,
		Mapper:     mapperInst,
		Dispatcher: dispatcher,
		Tab:        tab,
		Bus:        bus,
		Workspaces: pool,
	}

	sess := &session.SessionState{}
	eventsObs := &events.Observer{}
	obs := &observer.NetworkObserver{}
	met := metrics.New(cfg.MetricsPort)

	// Publish the capabilities other plugins consume before anything starts.
	deps.Session = sess
	deps.Observer = eventsObs

	// Every capability starts through one path, in order, and stops in reverse.
	reg := kernel.NewRegistry(sess, eventsObs, obs, met)
	if err := reg.Start(ctx, deps); err != nil {
		log.Fatalf("plugin startup: %v", err)
	}

	// Reap idle workspaces: a long-running daemon must not leak a tab and a
	// mapper for every client that ever connected.
	reapCtx, stopReap := context.WithCancel(ctx)
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			select {
			case <-reapCtx.Done():
				return
			case <-t.C:
				if n := pool.Reap(time.Duration(cfg.WorkspaceIdleMinutes) * time.Minute); n > 0 {
					log.Printf("released %d idle workspace(s); %d live", n, pool.Len())
				}
			}
		}
	}()

	cleanup := func() {
		stopReap()
		reg.Stop(ctx)
		_ = browserInst.Close(ctx)
	}
	return deps, reg, cleanup
}

// runMCP serves the MCP protocol over stdio (the default mode).
func runMCP() {
	configPath := flag.String("config", "", "path to config file (default config.yaml if present)")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("agentbrowser %s\n", Version)
		return
	}

	ctx := context.Background()
	cfg := loadConfig(*configPath)
	log.Printf("agentbrowser %s | mode=mcp browser_mode=%s cdp_url=%s", Version, cfg.BrowserMode, cfg.CDPURL)

	deps, reg, cleanup := bootstrap(ctx, cfg)
	defer cleanup()

	if err := reg.Add(ctx, &mcp.MCPProtocol{}, deps); err != nil {
		log.Fatalf("MCP server error: %v", err)
	}
}

// runHealthcheck probes the local HTTP transport. It exists so a container has a
// health probe that needs neither a shell nor curl — the runtime image is
// distroless.
func runHealthcheck(args []string) {
	fs := flag.NewFlagSet("healthcheck", flag.ExitOnError)
	url := fs.String("url", "http://127.0.0.1:8080/healthz", "health endpoint")
	_ = fs.Parse(args)

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(*url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "healthcheck: %s returned %d\n", *url, resp.StatusCode)
		os.Exit(1)
	}
	fmt.Println("ok")
}

// runMCPHTTP serves the same tool surface over MCP Streamable HTTP, so many
// agents can share one browser daemon instead of each spawning its own stdio
// process.
func runMCPHTTP(args []string) {
	fs := flag.NewFlagSet("mcp-http", flag.ExitOnError)
	configPath := fs.String("config", "", "path to config file")
	addr := fs.String("addr", ":8080", "listen address")
	_ = fs.Parse(args)

	ctx := context.Background()
	cfg := loadConfig(*configPath)
	log.Printf("agentbrowser %s | mode=mcp-http addr=%s browser_mode=%s cdp_url=%s", Version, *addr, cfg.BrowserMode, cfg.CDPURL)

	deps, reg, cleanup := bootstrap(ctx, cfg)
	defer cleanup()

	proto := mcphttp.New(mcphttp.Config{
		Addr:           *addr,
		Token:          cfg.HTTPToken,
		TLSCert:        cfg.TLSCert,
		TLSKey:         cfg.TLSKey,
		AllowLocalhost: cfg.AllowLocalhost,
		IdleTTL:        time.Duration(cfg.WorkspaceIdleMinutes) * time.Minute,
	})
	if err := reg.Add(ctx, proto, deps); err != nil {
		log.Fatalf("HTTP server error: %v", err)
	}

	scheme := "http"
	if cfg.TLSCert != "" {
		scheme = "https"
	}
	if cfg.HTTPToken == "" {
		log.Printf("WARNING: no AGENTBROWSER_HTTP_TOKEN set — %s://%s/mcp is unauthenticated", scheme, proto.Addr())
	}
	log.Printf("MCP over %s listening on %s/mcp — the browser connects lazily on first call", scheme, proto.Addr())

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Printf("shutting down")
}

// runServe runs the long-lived daemon that the CLI commands talk to.
func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	configPath := fs.String("config", "", "path to config file")
	sockPath := fs.String("socket", "", "unix socket path (default $AGENTBROWSER_SOCK or /tmp/agentbrowser.sock)")
	_ = fs.Parse(args)

	ctx := context.Background()
	cfg := loadConfig(*configPath)
	log.Printf("agentbrowser %s | mode=serve browser_mode=%s cdp_url=%s", Version, cfg.BrowserMode, cfg.CDPURL)

	deps, reg, cleanup := bootstrap(ctx, cfg)
	defer cleanup()

	path := *sockPath
	if path == "" {
		path = socket.DefaultPath()
	}
	if err := reg.Add(ctx, socket.New(path), deps); err != nil {
		log.Fatalf("failed to start daemon: %v", err)
	}

	log.Printf("daemon listening on %s — the browser connects lazily on first command", path)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Printf("shutting down")
}

func printHelp() {
	fmt.Print(`agentbrowser — a browser for AI coding agents

Start the daemon once, then drive the web with simple commands:

  agentbrowser serve                 start the daemon (owns the browser session)
  agentbrowser mcp-http [--addr :8080]   serve MCP over Streamable HTTP (shared)
  agentbrowser healthcheck           probe the local /healthz (for containers)

Then, from your agent or shell:

  agentbrowser open <url>            go to a URL
  agentbrowser read [--max-chars N] [--offset N] [--selector CSS]
  agentbrowser snapshot              accessibility tree (roles + names)
  agentbrowser map                   interactive elements with refs
  agentbrowser click <ref>
  agentbrowser fill <ref> <value>
  agentbrowser select <ref> <value>
  agentbrowser check <ref> [--uncheck]
  agentbrowser upload <ref> <path>
  agentbrowser submit <ref>
  agentbrowser wait <js-condition> [--timeout-ms N]
  agentbrowser eval <js>             run JS, print its value
  agentbrowser extract '<json>'      named fields by CSS selector -> JSON
  agentbrowser assert <js-condition> PASS or FAIL
  agentbrowser totp <base32-secret>  current 2FA code
  agentbrowser screenshot [--full-page] [--out file.png]   save a PNG
  agentbrowser pdf [--landscape] [--background] [--out file.pdf]   save a PDF
  agentbrowser console | network | dialogs   what the page did
  agentbrowser find "<text>" [--by role|regex]   locate elements, get refs
  agentbrowser emulate [--width N --height N --mobile --timezone X --locale X --offline]
  agentbrowser block "*.png,*/ads/*"   drop matching requests (determinism)
  agentbrowser ask "<question>"      hand control to a human (2FA, CAPTCHA)
  agentbrowser back | forward | reload | url
  agentbrowser tabs [list|open|switch|close] [id]
  agentbrowser session save <path> | session load <path>
  agentbrowser run <recipe.json>     run a recorded workflow, PASS/FAIL
  agentbrowser bench [dir]           score every recipe in a directory
  agentbrowser ping

Refs are stable across commands, so you can map once and click repeatedly.
Run with no arguments to serve MCP over stdio instead.
`)
}
