package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"agentbrowser/contracts"
	"agentbrowser/kernel"
	auth "agentbrowser/plugins/action-auth"
	click "agentbrowser/plugins/action-click"
	fill "agentbrowser/plugins/action-fill"
	form "agentbrowser/plugins/action-form"
	navigate "agentbrowser/plugins/action-navigate"
	browser "agentbrowser/plugins/browser-lightpanda"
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
}

func defaults() Config {
	return Config{
		BrowserMode: "lightpanda",
		CDPURL:      "ws://127.0.0.1:9222",
		PinchTabURL: "http://127.0.0.1:8080",
		Headless:    true,
		MetricsPort: 9090,
		Mode:        "attach",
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
func newDispatcher(m *mapper.ZeroDOMMapper) *Dispatcher {
	return &Dispatcher{
		Mapper:         m,
		FillAction:     &fill.FillAction{HandleMap: m.HandleMap},
		ClickAction:    &click.ClickAction{HandleMap: m.HandleMap},
		NavigateAction: &navigate.NavigateAction{},
		FormAction:     &form.FormAction{HandleMap: m.HandleMap},
		AuthAction:     &auth.AuthAction{},
	}
}

// workspace is one client's isolated tab + mapper + dispatcher.
type workspace struct {
	tab        contracts.Tab
	mapper     contracts.PageMapper
	dispatcher contracts.ActionDispatcher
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
	mu          sync.Mutex
	byClient    map[string]*workspace
}

func newWorkspacePool(b *browser.LightpandaBrowser, pinchTabURL string) *workspacePool {
	return &workspacePool{browser: b, pinchTabURL: pinchTabURL, byClient: map[string]*workspace{}}
}

func (p *workspacePool) For(clientID string) (contracts.Workspace, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if w, ok := p.byClient[clientID]; ok {
		return w, nil
	}
	tab, err := p.browser.NewTab(context.Background())
	if err != nil {
		return nil, err
	}
	m := mapper.NewZeroDOMMapper(p.pinchTabURL)
	w := &workspace{tab: tab, mapper: m, dispatcher: newDispatcher(m)}
	p.byClient[clientID] = w
	return w, nil
}

func (p *workspacePool) Release(clientID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.byClient, clientID)
}

// bootstrap builds the browser, mapper, dispatcher and the session/observer
// plugins, returning the dependency set every protocol plugin consumes.
func bootstrap(ctx context.Context, cfg Config) (kernel.Dependencies, func()) {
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
		Workspaces: newWorkspacePool(browserInst, cfg.PinchTabURL),
	}

	sess := &session.SessionState{}
	if err := sess.Init(ctx, deps); err != nil {
		log.Fatalf("failed to init session-state: %v", err)
	}
	_ = sess.Start(ctx)
	deps.Session = sess

	eventsObs := &events.Observer{}
	if err := eventsObs.Init(ctx, deps); err != nil {
		log.Fatalf("failed to init observer-events: %v", err)
	}
	_ = eventsObs.Start(ctx)
	deps.Observer = eventsObs

	obs := &observer.NetworkObserver{}
	_ = obs.Init(ctx, deps)
	_ = obs.Start(ctx)

	met := metrics.New(cfg.MetricsPort)
	_ = met.Init(ctx, deps)
	_ = met.Start(ctx)

	cleanup := func() {
		_ = met.Stop(ctx)
		_ = obs.Stop(ctx)
		_ = eventsObs.Stop(ctx)
		_ = sess.Stop(ctx)
		_ = browserInst.Close(ctx)
	}
	return deps, cleanup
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

	deps, cleanup := bootstrap(ctx, cfg)
	defer cleanup()

	proto := &mcp.MCPProtocol{}
	if err := proto.Init(ctx, deps); err != nil {
		log.Fatalf("failed to initialize MCP protocol: %v", err)
	}
	if err := proto.Start(ctx); err != nil {
		log.Fatalf("MCP server error: %v", err)
	}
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

	deps, cleanup := bootstrap(ctx, cfg)
	defer cleanup()

	proto := mcphttp.New(*addr)
	if err := proto.Init(ctx, deps); err != nil {
		log.Fatalf("failed to init HTTP protocol: %v", err)
	}
	if err := proto.Start(ctx); err != nil {
		log.Fatalf("HTTP server error: %v", err)
	}
	defer proto.Stop(ctx)

	log.Printf("MCP over HTTP listening on %s — the browser connects lazily on first call", *addr)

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

	deps, cleanup := bootstrap(ctx, cfg)
	defer cleanup()

	path := *sockPath
	if path == "" {
		path = socket.DefaultPath()
	}
	proto := socket.New(path)
	if err := proto.Init(ctx, deps); err != nil {
		log.Fatalf("failed to init CLI protocol: %v", err)
	}
	if err := proto.Start(ctx); err != nil {
		log.Fatalf("failed to start daemon: %v", err)
	}
	defer proto.Stop(ctx)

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
