package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	yaml "github.com/goccy/go-yaml"

	"openwebhands/contracts"
	"openwebhands/kernel"
	browser "openwebhands/plugins/browser-cdp"
	extension "openwebhands/plugins/browser-extension"
	dispatcher "openwebhands/plugins/dispatcher-default"
	mapper "openwebhands/plugins/mapper-zerodom"
	audit "openwebhands/plugins/observer-audit"
	events "openwebhands/plugins/observer-events"
	observer "openwebhands/plugins/observer-network"
	mcp "openwebhands/plugins/protocol-mcp"
	socket "openwebhands/plugins/protocol-socket"
	"openwebhands/plugins/record"
	session "openwebhands/plugins/session-state"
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
	// Mode is "launch" (default) or "attach".
	Mode string
	// Proxy and UserAgent are optional; Proxy needs launch mode.
	Proxy     string
	UserAgent string
	// Extensions are unpacked extension directories to load into the browser.
	// Launch mode only, because a browser we merely attached to is already running.
	Extensions []string

	// Deployment limits.
	// MaxWorkspaces caps concurrent clients (0 = unlimited).
	MaxWorkspaces int
	// ExtensionAddr is the loopback address the browser extension dials.
	ExtensionAddr string

	// WorkspaceIdleMinutes frees a client's tab after this much inactivity.

	// token and keys so they do not appear in `ps`.

	// Quotas, enforced per tenant. Zero means that limit is off.

	// Profile is a persistent browser profile directory.
	Profile string

	// Record keeps a replayable timeline of the session.
	Record bool
}

func defaults() Config {
	return Config{
		BrowserMode: "chrome",
		CDPURL:      "ws://127.0.0.1:9222",
		PinchTabURL: "",
		Headless:    true,
		MetricsPort: 9090,
		Mode:        "launch",

		MaxWorkspaces: 50,
	}
}

// fileConfig mirrors config.yaml. Every field is a pointer so that a key which
// is absent stays distinguishable from one set to its zero value — "no opinion"
// versus "explicitly off".
type fileConfig struct {
	BrowserMode   *string `yaml:"browser_mode"`
	CDPURL        *string `yaml:"cdp_url"`
	PinchTabURL   *string `yaml:"pinchtab_url"`
	Headless      *bool   `yaml:"headless"`
	MetricsPort   *int    `yaml:"metrics_port"`
	Mode          *string `yaml:"mode"`
	Proxy         *string `yaml:"proxy"`
	ProxyURL      *string `yaml:"proxy_url"`
	UserAgent     *string `yaml:"user_agent"`
	MaxWorkspaces *int    `yaml:"max_workspaces"`
	Profile       *string `yaml:"profile"`
	Record        *bool   `yaml:"record"`
}

// applyFile reads config.yaml over the defaults. A real YAML parser does the
// reading now: the hand-rolled line splitter this replaces could not tell a
// quoted value from a trailing comment without a special case for each, and it
// had already missed a key — the shipped file says `proxy_url`, while the parser
// looked for `proxy`, so a proxy set in the file silently did nothing.
func (c *Config) applyFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var f fileConfig
	if err := yaml.Unmarshal(data, &f); err != nil {
		return fmt.Errorf("parse YAML: %w", err)
	}
	setStr := func(dst *string, v *string) {
		if v != nil {
			*dst = *v
		}
	}
	setInt := func(dst *int, v *int) {
		if v != nil {
			*dst = *v
		}
	}
	setBool := func(dst *bool, v *bool) {
		if v != nil {
			*dst = *v
		}
	}
	setStr(&c.BrowserMode, f.BrowserMode)
	setStr(&c.CDPURL, f.CDPURL)
	setStr(&c.PinchTabURL, f.PinchTabURL)
	setBool(&c.Headless, f.Headless)
	setInt(&c.MetricsPort, f.MetricsPort)
	setStr(&c.Mode, f.Mode)
	setStr(&c.Proxy, f.Proxy)
	setStr(&c.Proxy, f.ProxyURL) // the key the shipped config.yaml actually uses
	setStr(&c.UserAgent, f.UserAgent)
	setInt(&c.MaxWorkspaces, f.MaxWorkspaces)
	setStr(&c.Profile, f.Profile)
	setBool(&c.Record, f.Record)
	return nil
}

func (c *Config) applyEnv() error {
	setInt := func(name, value string, dst *int) error {
		if value == "" {
			return nil
		}
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("%s must be an integer, got %q", name, value)
		}
		*dst = n
		return nil
	}
	setBool := func(name, value string, dst *bool) error {
		if value == "" {
			return nil
		}
		b, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("%s must be true or false, got %q", name, value)
		}
		*dst = b
		return nil
	}
	if v := os.Getenv("BROWSER_MODE"); v != "" {
		c.BrowserMode = v
	}
	if v := os.Getenv("CDP_URL"); v != "" {
		c.CDPURL = v
	}
	if v := os.Getenv("PINCHTAB_URL"); v != "" {
		c.PinchTabURL = v
	}
	if err := setBool("HEADLESS", os.Getenv("HEADLESS"), &c.Headless); err != nil {
		return err
	}
	if err := setInt("METRICS_PORT", os.Getenv("METRICS_PORT"), &c.MetricsPort); err != nil {
		return err
	}
	if v := os.Getenv("BROWSER_LAUNCH_MODE"); v != "" {
		c.Mode = v
	}
	if err := setBool("OPENWEBHANDS_RECORD", contracts.Env("RECORD"), &c.Record); err != nil {
		return err
	}
	if v := os.Getenv("BROWSER_PROFILE"); v != "" {
		c.Profile = v
	}
	if v := contracts.Env("EXTENSIONS"); v != "" {
		// Comma-separated. A path may not contain a comma, so a plain split is
		// enough and quoting rules would be inventing syntax nobody asked for.
		for _, e := range strings.Split(v, ",") {
			if e = strings.TrimSpace(e); e != "" {
				c.Extensions = append(c.Extensions, e)
			}
		}
	}
	if v := os.Getenv("PROXY_URL"); v != "" {
		c.Proxy = v
	}
	if v := os.Getenv("USER_AGENT"); v != "" {
		c.UserAgent = v
	}
	if err := setInt("OPENWEBHANDS_MAX_WORKSPACES", contracts.Env("MAX_WORKSPACES"), &c.MaxWorkspaces); err != nil {
		return err
	}
	return nil
}

func loadConfig(path string) (Config, error) {
	cfg := defaults()
	useDefaultPath := path == ""
	if path == "" {
		path = "config.yaml"
	}
	if err := cfg.applyFile(path); err != nil && !(useDefaultPath && os.IsNotExist(err)) {
		return Config{}, fmt.Errorf("config %q: %w", path, err)
	}
	if err := cfg.applyEnv(); err != nil {
		return Config{}, err
	}
	if err := validateConfig(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func validateConfig(cfg Config) error {
	if cfg.BrowserMode != "chrome" {
		return fmt.Errorf("unsupported browser_mode %q (currently supported: chrome)", cfg.BrowserMode)
	}
	if cfg.Mode != "launch" && cfg.Mode != "attach" {
		return fmt.Errorf("invalid mode %q (use launch or attach)", cfg.Mode)
	}
	if cfg.MetricsPort < 0 || cfg.MetricsPort > 65535 {
		return fmt.Errorf("metrics_port must be between 0 and 65535, got %d", cfg.MetricsPort)
	}
	if cfg.MaxWorkspaces < 0 {
		return fmt.Errorf("max_workspaces must be zero or positive")
	}
	return nil
}

func mustLoadConfig(path string) Config {
	cfg, err := loadConfig(path)
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}
	return cfg
}

// --- lifecycle --------------------------------------------------------------
//
// init and doctor. The point is that setting this up is a command rather than a
// page of documentation: doctor writes the MCP entry your agent needs.

// runInit writes a starter config and a token.
func runInit(args []string) {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	force := fs.Bool("force", false, "overwrite an existing config.yaml")
	_ = fs.Parse(args)

	if _, err := os.Stat("config.yaml"); err == nil && !*force {
		fmt.Println("config.yaml already exists — left alone (use --force to overwrite)")
		fmt.Println("Nothing was written. Use --force to replace it.")
		return
	}
	token := randomToken()
	starter := "# " + contracts.ProductName + " configuration.\n" +
		"# Environment variables override this file. Keep this file private.\n\n" +
		"browser_mode: chrome\n" +
		"mode: launch            # own the browser; no debug port to open\n" +
		"headless: true\n" +
		"\n# Required bearer token for the HTTP transport.\n" +
		"http_token: \"" + token + "\"\n" +
		"\n# Per-tenant quotas. 0 turns a limit off.\n" +
		"max_requests_per_minute: 600\n" +
		"max_concurrent: 20\n"
	if err := os.WriteFile("config.yaml", []byte(starter), 0o600); err != nil {
		log.Fatalf("writing config.yaml: %v", err)
	}
	fmt.Println("wrote config.yaml with a new HTTP bearer token (file mode 0600)")
	fmt.Printf("\nBearer token:\n\n  %s\n\n", token)
	fmt.Println("The token is stored in config.yaml; keep it private or export OPENWEBHANDS_HTTP_TOKEN to override it.")
	fmt.Println("Then run:  " + contracts.ProductName + " doctor --browser")
}

// randomToken returns a 32-byte hex token, the same shape the docs suggest.
func randomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Fatalf("generating a token: %v", err)
	}
	return hex.EncodeToString(b)
}
func main() {
	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "serve":
			runServe(args[1:])
			return
		case "extension":
			runExtension(args[1:])
			return
		case "demo":
			runDemo(args[1:])
			return
		case "doctor":
			runDoctor(args[1:])
			return
		case "init":
			runInit(args[1:])
			return
		case "help", "-h", "--help":
			printHelp()
			return
		case "version", "--version":
			fmt.Printf("%s %s\n", contracts.ProductName, Version)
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
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		printHelp()
		os.Exit(2)
	}
	runMCP()
}

// newDispatcher wires the action plugins to a mapper's handle map.
// workspaceIdleTimeout frees a client's tab after this much inactivity.
const workspaceIdleTimeout = 30 * time.Minute

// newDriver picks the browser behind the same contract. "extension" drives the
// browser the person already has open, through the extension; anything else
// launches or attaches over CDP.
func newDriver(cfg Config) contracts.Browser {
	if cfg.BrowserMode == "extension" {
		token, err := extension.LoadOrCreateToken()
		if err != nil {
			log.Fatalf("extension token: %v", err)
		}
		relay := extension.NewRelay(extensionAddr(cfg), token)
		log.Printf("waiting for the extension on %s", relay.URL())
		log.Printf("pairing token: %s", token)
		return extension.New(relay)
	}
	return browser.NewCDPBrowser(cfg.CDPURL)
}

func extensionAddr(cfg Config) string {
	if cfg.ExtensionAddr != "" {
		return cfg.ExtensionAddr
	}
	return "127.0.0.1:8787"
}

// isolatedTabs is a driver that can open a tab in its own browser context.
type isolatedTabs interface {
	NewIsolatedTab(ctx context.Context) (contracts.Tab, error)
}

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

// workspacePool builds one workspace per client id. HTTP tenant keys receive
// isolated browser contexts; local MCP sessions keep default-profile tabs.
type workspacePool struct {
	browser     contracts.Browser
	pinchTabURL string
	max         int
	// extractor and pdfReader are shared by every workspace's mapper: both are
	// stateless, and the same plugin instances are what the dependency carries.
	extractor contracts.Extractor
	pdfReader contracts.PDFReader
	mu        sync.Mutex
	byClient  map[string]*workspace
}

func newWorkspacePool(b contracts.Browser, pinchTabURL string, max int, ext contracts.Extractor, pdf contracts.PDFReader) *workspacePool {
	return &workspacePool{browser: b, pinchTabURL: pinchTabURL, max: max, extractor: ext, pdfReader: pdf, byClient: map[string]*workspace{}}
}

func (p *workspacePool) For(clientID string) (contracts.Workspace, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if w, ok := p.byClient[clientID]; ok {
		w.lastUsed = time.Now()
		return w, nil
	}
	if p.max > 0 && len(p.byClient) >= p.max {
		return nil, fmt.Errorf("workspace limit reached (%d) — release clients or raise OPENWEBHANDS_MAX_WORKSPACES", p.max)
	}
	var tab contracts.Tab
	var err error
	if contracts.IsTenantWorkspaceKey(clientID) {
		// An isolated browser context is a CDP-driver capability. A driver that
		// cannot create one gets a plain tab rather than failing the workspace.
		if iso, ok := p.browser.(isolatedTabs); ok {
			tab, err = iso.NewIsolatedTab(context.Background())
		} else {
			tab, err = p.browser.NewTab(context.Background())
		}
	} else {
		tab, err = p.browser.NewTab(context.Background())
	}
	if err != nil {
		return nil, err
	}
	m := mapper.NewZeroDOMMapper(p.pinchTabURL)
	if p.extractor != nil {
		m.SetExtractor(p.extractor)
	}
	if p.pdfReader != nil {
		m.SetPDFReader(p.pdfReader)
	}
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

	browserInst := newDriver(cfg)
	if err := browserInst.Launch(ctx, contracts.LaunchConfig{
		Headless:    cfg.Headless,
		UserDataDir: cfg.Profile,
		Mode:        cfg.Mode,
		Proxy:       cfg.Proxy,
		UserAgent:   cfg.UserAgent,
		Extensions:  cfg.Extensions,
	}); err != nil {
		log.Fatalf("failed to configure browser: %v", err)
	}
	recorderInst := record.New()

	pool := newWorkspacePool(browserInst, cfg.PinchTabURL, cfg.MaxWorkspaces, nil, nil)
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

	// Publish the capabilities other plugins consume before anything starts.
	deps.Session = sess
	deps.Observer = eventsObs
	deps.Recorder = recorderInst

	// Every capability starts through one path, in order, and stops in reverse.
	reg := kernel.NewRegistry(sess, eventsObs, obs, &audit.Audit{})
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
				if n := pool.Reap(workspaceIdleTimeout); n > 0 {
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
		fmt.Printf("%s %s\n", contracts.ProductName, Version)
		return
	}

	ctx := context.Background()
	cfg := mustLoadConfig(*configPath)
	log.Printf("%s %s | mode=mcp browser_mode=%s cdp_url=%s", contracts.ProductName, Version, cfg.BrowserMode, cfg.CDPURL)

	deps, reg, cleanup := bootstrap(ctx, cfg)
	defer cleanup()

	if err := reg.Add(ctx, &mcp.MCPProtocol{}, deps); err != nil {
		log.Fatalf("MCP server error: %v", err)
	}
}

// runExtension serves MCP over stdio while driving the browser the person
// already has open, through the extension. It is the local-first path: no
// relaunch, no separate profile, the tabs and logins that are already there.
func runExtension(args []string) {
	fs := flag.NewFlagSet("extension", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:8787", "loopback address the extension dials")
	configPath := fs.String("config", "", "path to config file")
	_ = fs.Parse(args)

	ctx := context.Background()
	cfg := mustLoadConfig(*configPath)
	cfg.BrowserMode = "extension"
	cfg.ExtensionAddr = *addr
	log.Printf("%s %s | mode=extension addr=%s", contracts.ProductName, Version, *addr)

	deps, reg, cleanup := bootstrap(ctx, cfg)
	defer cleanup()

	if err := reg.Add(ctx, &mcp.MCPProtocol{}, deps); err != nil {
		log.Fatalf("MCP server error: %v", err)
	}
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	configPath := fs.String("config", "", "path to config file")
	sockPath := fs.String("socket", "", "unix socket path (default $OPENWEBHANDS_SOCK or /tmp/openwebhands.sock)")
	_ = fs.Parse(args)

	ctx := context.Background()
	cfg := mustLoadConfig(*configPath)
	log.Printf("%s %s | mode=serve browser_mode=%s cdp_url=%s", contracts.ProductName, Version, cfg.BrowserMode, cfg.CDPURL)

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

func probeBrowser(ctx context.Context, cfg Config) error {
	browserInst := browser.NewCDPBrowser(cfg.CDPURL)
	profile := ""
	if cfg.Mode == "launch" {
		var err error
		profile, err = os.MkdirTemp("", "openwebhands-doctor-")
		if err != nil {
			return fmt.Errorf("create temporary browser profile: %w", err)
		}
		defer os.RemoveAll(profile)
	}
	if err := browserInst.Launch(ctx, contracts.LaunchConfig{
		Headless:    cfg.Headless,
		UserDataDir: profile,
		Mode:        cfg.Mode,
		Proxy:       cfg.Proxy,
		UserAgent:   cfg.UserAgent,
		Extensions:  cfg.Extensions,
	}); err != nil {
		return fmt.Errorf("configure browser: %w", err)
	}
	defer func() { _ = browserInst.Close(context.Background()) }()

	tab, err := browserInst.NewTab(ctx)
	if err != nil {
		return fmt.Errorf("create browser tab: %w", err)
	}
	defer func() { _ = browserInst.CloseTab(context.Background(), tab.ID()) }()
	if err := tab.Navigate(ctx, "about:blank"); err != nil {
		return fmt.Errorf("open about:blank: %w", err)
	}
	url, err := tab.Eval(ctx, "location.href")
	if err != nil {
		return fmt.Errorf("read browser page state: %w", err)
	}
	if url != "about:blank" {
		return fmt.Errorf("browser opened %q instead of about:blank", url)
	}
	return nil
}

func printHelp() {
	fmt.Print(contracts.ProductName + ` — the web, in your agent's hands

Start the daemon once, then drive the web with simple commands:

  openwebhands doctor [--browser] [--client ID] [--print] [--yes]
                                      diagnose local setup; ask y/n before agent-config changes
  openwebhands serve                 start the daemon (owns the browser session)
  openwebhands extension             serve MCP over stdio against the browser you
                                     already have open, through the extension

Then, from your agent or shell:

  openwebhands open <url>            go to a URL
  openwebhands read [--max-chars N] [--offset N] [--selector CSS]
  openwebhands snapshot              accessibility tree (roles + names)
  openwebhands download --target \"Download receipt\"  save the file a click produces
  openwebhands look                      see the page the way a person would
  openwebhands map                   interactive elements with refs
	  openwebhands click <ref> | --target "visible name"
	  openwebhands fill <ref> <value>
	  openwebhands select <ref> <value>
	  openwebhands check <ref> [--uncheck]
	  openwebhands hover <ref>             move the pointer over an element
	  openwebhands drag <ref> <dx> <dy>    drag an element
	  openwebhands keys "Enter"            press a key or chord
	  openwebhands scroll <pixels>         move the page by a pixel delta
	  openwebhands upload <ref> <path>
	  openwebhands submit <ref>
	  openwebhands wait <js-condition> [--timeout-ms N]
  openwebhands eval <js>             run JS, print its value
  openwebhands extract '<json>'      named fields by CSS selector -> JSON
  openwebhands assert <js-condition> PASS or FAIL
  openwebhands totp <base32-secret>  current 2FA code
  openwebhands screenshot [--full-page] [--out file.png]   save a PNG
  openwebhands pdf [--landscape] [--background] [--out file.pdf]   save a PDF
  openwebhands console | network | dialogs   what the page did
  openwebhands find "<text>" [--by role|regex]   locate elements, get refs
  openwebhands emulate [--width N --height N --mobile --timezone X --locale X --offline]
  openwebhands block "*.png,*/ads/*"   drop matching requests (determinism)
  openwebhands ask "<question>"      request a human input; does not solve site challenges
  openwebhands back | forward | reload | url
  openwebhands tabs [list|open|switch|close] [id]
  openwebhands session save <path> | session load <path>
  openwebhands run <recipe.json>     run a recorded workflow, PASS/FAIL
  openwebhands bench [dir]           score every recipe in a directory
  openwebhands ping
  openwebhands --version             print the binary version

Refs are stable across commands, so you can map once and click repeatedly.
Run with no arguments to serve MCP over stdio instead.
`)
}
