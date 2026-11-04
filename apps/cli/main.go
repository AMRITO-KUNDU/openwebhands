package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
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
	captcha "openwebhands/plugins/captcha-solver"
	dispatcher "openwebhands/plugins/dispatcher-default"
	extract "openwebhands/plugins/extract-trafilatura"
	limitsPkg "openwebhands/plugins/limits-default"
	mapper "openwebhands/plugins/mapper-zerodom"
	audit "openwebhands/plugins/observer-audit"
	events "openwebhands/plugins/observer-events"
	metrics "openwebhands/plugins/observer-metrics"
	observer "openwebhands/plugins/observer-network"
	"openwebhands/plugins/observer-webhook"
	mcphttp "openwebhands/plugins/protocol-http"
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
	// Stealth hides the automated-browser tells. On by default.
	Stealth bool
	// Extensions are unpacked extension directories to load into the browser.
	// Launch mode only, because a browser we merely attached to is already running.
	Extensions []string

	// Deployment limits.
	// MaxWorkspaces caps concurrent clients (0 = unlimited).
	MaxWorkspaces int
	// WorkspaceIdleMinutes frees a client's tab after this much inactivity.
	WorkspaceIdleMinutes int

	// HTTP transport (openwebhands mcp-http). Prefer the environment for the
	// token and keys so they do not appear in `ps`.
	HTTPToken string
	// Tokens maps bearer token -> tenant, for multi-tenant deployments.
	Tokens         map[string]string
	TLSCert        string
	TLSKey         string
	AllowLocalhost bool

	// Quotas, enforced per tenant. Zero means that limit is off.
	MaxRequestsPerMinute int
	MaxConcurrent        int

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
		Stealth:     true,

		MaxWorkspaces:        50,
		WorkspaceIdleMinutes: 30,
		MaxRequestsPerMinute: 600,
		MaxConcurrent:        20,
	}
}

// fileConfig mirrors config.yaml. Every field is a pointer so that a key which
// is absent stays distinguishable from one set to its zero value — "no opinion"
// versus "explicitly off".
type fileConfig struct {
	BrowserMode          *string `yaml:"browser_mode"`
	CDPURL               *string `yaml:"cdp_url"`
	PinchTabURL          *string `yaml:"pinchtab_url"`
	Headless             *bool   `yaml:"headless"`
	MetricsPort          *int    `yaml:"metrics_port"`
	Mode                 *string `yaml:"mode"`
	Proxy                *string `yaml:"proxy"`
	ProxyURL             *string `yaml:"proxy_url"`
	UserAgent            *string `yaml:"user_agent"`
	Stealth              *bool   `yaml:"stealth"`
	MaxWorkspaces        *int    `yaml:"max_workspaces"`
	WorkspaceIdleMinutes *int    `yaml:"workspace_idle_minutes"`
	HTTPToken            *string `yaml:"http_token"`
	Tokens               *string `yaml:"tokens"`
	TLSCert              *string `yaml:"tls_cert"`
	TLSKey               *string `yaml:"tls_key"`
	AllowLocalhost       *bool   `yaml:"allow_localhost"`
	MaxRequestsPerMinute *int    `yaml:"max_requests_per_minute"`
	MaxConcurrent        *int    `yaml:"max_concurrent"`
	Profile              *string `yaml:"profile"`
	Record               *bool   `yaml:"record"`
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
	setBool(&c.Stealth, f.Stealth)
	setInt(&c.MaxWorkspaces, f.MaxWorkspaces)
	setInt(&c.WorkspaceIdleMinutes, f.WorkspaceIdleMinutes)
	setStr(&c.HTTPToken, f.HTTPToken)
	if f.Tokens != nil {
		c.Tokens = parseTokens(*f.Tokens)
	}
	setStr(&c.TLSCert, f.TLSCert)
	setStr(&c.TLSKey, f.TLSKey)
	setBool(&c.AllowLocalhost, f.AllowLocalhost)
	setInt(&c.MaxRequestsPerMinute, f.MaxRequestsPerMinute)
	setInt(&c.MaxConcurrent, f.MaxConcurrent)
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
	if err := setInt("OPENWEBHANDS_MAX_REQUESTS_PER_MINUTE", contracts.Env("MAX_REQUESTS_PER_MINUTE"), &c.MaxRequestsPerMinute); err != nil {
		return err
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
	if err := setInt("OPENWEBHANDS_MAX_CONCURRENT", contracts.Env("MAX_CONCURRENT"), &c.MaxConcurrent); err != nil {
		return err
	}
	if v := os.Getenv("PROXY_URL"); v != "" {
		c.Proxy = v
	}
	if v := os.Getenv("USER_AGENT"); v != "" {
		c.UserAgent = v
	}
	if err := setBool("STEALTH", os.Getenv("STEALTH"), &c.Stealth); err != nil {
		return err
	}
	if err := setInt("OPENWEBHANDS_MAX_WORKSPACES", contracts.Env("MAX_WORKSPACES"), &c.MaxWorkspaces); err != nil {
		return err
	}
	if err := setInt("OPENWEBHANDS_WORKSPACE_IDLE_MINUTES", contracts.Env("WORKSPACE_IDLE_MINUTES"), &c.WorkspaceIdleMinutes); err != nil {
		return err
	}
	if v := contracts.Env("HTTP_TOKEN"); v != "" {
		c.HTTPToken = v
	}
	if v := contracts.Env("TOKENS"); v != "" {
		c.Tokens = parseTokens(v)
	}
	if v := contracts.Env("TLS_CERT"); v != "" {
		c.TLSCert = v
	}
	if v := contracts.Env("TLS_KEY"); v != "" {
		c.TLSKey = v
	}
	if err := setBool("OPENWEBHANDS_ALLOW_LOCALHOST", contracts.Env("ALLOW_LOCALHOST"), &c.AllowLocalhost); err != nil {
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
	if cfg.MaxWorkspaces < 0 || cfg.WorkspaceIdleMinutes < 0 || cfg.MaxRequestsPerMinute < 0 || cfg.MaxConcurrent < 0 {
		return fmt.Errorf("workspace and request limits must be zero or positive")
	}
	if (cfg.TLSCert == "") != (cfg.TLSKey == "") {
		return fmt.Errorf("configure both TLS_CERT and TLS_KEY, or neither")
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
// init, start, status, stop. The point is that setting this up is a command
// rather than a page of documentation: start prints the endpoint, the token and a
// client config that can be pasted straight into an agent.

// runInit writes a starter config and a token.
func runInit(args []string) {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	force := fs.Bool("force", false, "overwrite an existing config.yaml")
	_ = fs.Parse(args)

	if _, err := os.Stat("config.yaml"); err == nil && !*force {
		fmt.Println("config.yaml already exists — left alone (use --force to overwrite)")
		fmt.Println("No token was generated. If this config has no HTTP token, run init --force or set OPENWEBHANDS_HTTP_TOKEN.")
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
	fmt.Println("Then run:  " + contracts.ProductName + " start")
}

// randomToken returns a 32-byte hex token, the same shape the docs suggest.
func randomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Fatalf("generating a token: %v", err)
	}
	return hex.EncodeToString(b)
}

func httpEndpoint(scheme, addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return scheme + "://" + addr
	}
	if host == "" {
		host = "127.0.0.1"
	}
	return scheme + "://" + net.JoinHostPort(host, port)
}

// runStart brings the stack up and prints what a caller needs to connect.
func runStart(args []string) {
	fs := flag.NewFlagSet("start", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:8080", "listen address (loopback by default)")
	_ = fs.Parse(args)

	cfg := mustLoadConfig("")
	token := cfg.HTTPToken
	note := "not configured (run init or set OPENWEBHANDS_HTTP_TOKEN; startup will fail)"
	switch {
	case len(cfg.Tokens) > 0:
		note = "one of the configured tokens"
		token = ""
	case token != "":
		note = "the token below"
	}

	fmt.Printf("%s %s\n\n", contracts.ProductName, Version)
	scheme := "http"
	if cfg.TLSCert != "" && cfg.TLSKey != "" {
		scheme = "https"
	}
	endpoint := httpEndpoint(scheme, *addr)
	fmt.Printf("  MCP endpoint   %s/mcp\n", endpoint)
	fmt.Printf("  Health         %s/healthz\n", endpoint)
	fmt.Printf("  Metrics        http://127.0.0.1:%d/metrics\n", cfg.MetricsPort)
	fmt.Printf("  Browser        %s (%s)\n", cfg.BrowserMode, cfg.Mode)
	fmt.Printf("  Auth           %s\n", note)
	if token != "" {
		fmt.Printf("  Token          %s\n", token)
		fmt.Printf("\n  MCP config for your agent:\n"+
			"    {\"mcpServers\":{\""+contracts.ProductName+"\":{\"type\":\"http\",\n"+
			"      \"url\":\"%s/mcp\",\n"+
			"      \"headers\":{\"Authorization\":\"Bearer %s\"}}}}\n", endpoint, token)
	}
	fmt.Println("\n  Running in the foreground. Ctrl-C to stop.")
	fmt.Println()

	runMCPHTTP(args)
}

// runStatus reports whether a deployment is up and what it is.
func runStatus(args []string) {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	base := fs.String("url", "http://127.0.0.1:8080", "the endpoint to check")
	_ = fs.Parse(args)

	client := &http.Client{Timeout: 5 * time.Second}
	alive := false
	for _, path := range []string{"/healthz", "/readyz"} {
		resp, err := client.Get(strings.TrimSuffix(*base, "/") + path)
		if err != nil {
			fmt.Printf("  %-8s unreachable (%v)\n", path, err)
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		_ = resp.Body.Close()
		fmt.Printf("  %-8s %s %s\n", path, resp.Status, strings.TrimSpace(string(body)))
		if resp.StatusCode == 200 {
			alive = true
		}
	}
	if !alive {
		fmt.Println("\nnothing is listening — start it with: " + contracts.ProductName + " start")
		os.Exit(1)
	}
}

// runStop explains rather than pretends.
//
// The server runs in the foreground, or as a container. A command that claimed to
// stop a process it does not own would be a lie, and a lie in a lifecycle command
// is worse than a missing one.
func runStop(args []string) {
	fs := flag.NewFlagSet("stop", flag.ExitOnError)
	base := fs.String("url", "http://127.0.0.1:8080", "the endpoint to check")
	_ = fs.Parse(args)

	client := &http.Client{Timeout: 5 * time.Second}
	if resp, err := client.Get(strings.TrimSuffix(*base, "/") + "/healthz"); err == nil {
		_ = resp.Body.Close()
		fmt.Printf("something is answering at %s.\n\n", *base)
		fmt.Println("This server runs in the foreground, so stopping it is the shell that")
		fmt.Println("started it: Ctrl-C, or the process manager that launched it.")
		fmt.Println("To stop it:      kill the process, or send SIGTERM")
		return
	}
	fmt.Printf("nothing is answering at %s.\n", *base)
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
		case "demo":
			runDemo(args[1:])
			return
		case "doctor":
			runDoctor(args[1:])
			return
		case "init":
			runInit(args[1:])
			return
		case "start":
			runStart(args[1:])
			return
		case "status":
			runStatus(args[1:])
			return
		case "stop":
			runStop(args[1:])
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
	browser     *browser.CDPBrowser
	pinchTabURL string
	max         int
	// extractor and pdfReader are shared by every workspace's mapper: both are
	// stateless, and the same plugin instances are what the dependency carries.
	extractor contracts.Extractor
	pdfReader contracts.PDFReader
	mu        sync.Mutex
	byClient  map[string]*workspace
}

func newWorkspacePool(b *browser.CDPBrowser, pinchTabURL string, max int, ext contracts.Extractor, pdf contracts.PDFReader) *workspacePool {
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
		tab, err = p.browser.NewIsolatedTab(context.Background())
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

	browserInst := browser.NewCDPBrowser(cfg.CDPURL)
	if err := browserInst.Launch(ctx, contracts.LaunchConfig{
		Headless:    cfg.Headless,
		UserDataDir: cfg.Profile,
		Mode:        cfg.Mode,
		Proxy:       cfg.Proxy,
		UserAgent:   cfg.UserAgent,
		Stealth:     cfg.Stealth,
		Extensions:  cfg.Extensions,
	}); err != nil {
		log.Fatalf("failed to configure browser: %v", err)
	}
	// The content extractor is a plugin: the best-measured open extractor today,
	// behind contracts.Extractor, so a better one is a new package and not a
	// change to the mapper.
	recorderInst := record.New()
	extractorInst := extract.New()
	pdfInst := extract.NewPDF()

	pool := newWorkspacePool(browserInst, cfg.PinchTabURL, cfg.MaxWorkspaces, extractorInst, pdfInst)
	tab, err := browserInst.NewTab(ctx)
	if err != nil {
		log.Fatalf("failed to create tab: %v", err)
	}

	mapperInst := mapper.NewZeroDOMMapper(cfg.PinchTabURL)
	mapperInst.SetExtractor(extractorInst)
	mapperInst.SetPDFReader(pdfInst)
	dispatcher := newDispatcher(mapperInst)

	deps := kernel.Dependencies{
		Browser:    browserInst,
		Mapper:     mapperInst,
		Dispatcher: dispatcher,
		Tab:        tab,
		Bus:        bus,
		Extractor:  extractorInst,
		PDFReader:  pdfInst,
		Workspaces: pool,
	}

	sess := &session.SessionState{}
	eventsObs := &events.Observer{}
	webhookObs := &webhook.Observer{}
	obs := &observer.NetworkObserver{}
	met := metrics.New(cfg.MetricsPort)

	// Publish the capabilities other plugins consume before anything starts.
	deps.Session = sess
	deps.Observer = eventsObs
	deps.Recorder = recorderInst
	deps.Captcha = captcha.New()

	// Every capability starts through one path, in order, and stops in reverse.
	reg := kernel.NewRegistry(sess, eventsObs, obs, met, &audit.Audit{}, webhookObs)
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

// parseTokens reads "tok1:team-a,tok2:team-b" into a token -> tenant map, so a
// multi-tenant deployment can be configured from one environment variable. A
// pair without a tenant maps to "default".
func parseTokens(spec string) map[string]string {
	out := map[string]string{}
	for _, pair := range strings.Split(spec, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		token, tenant, ok := strings.Cut(pair, ":")
		if !ok {
			tenant = "default"
		}
		out[strings.TrimSpace(token)] = strings.TrimSpace(tenant)
	}
	return out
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
	addr := fs.String("addr", "127.0.0.1:8080", "listen address (loopback by default)")
	_ = fs.Parse(args)

	ctx := context.Background()
	cfg := mustLoadConfig(*configPath)
	log.Printf("%s %s | mode=mcp-http addr=%s browser_mode=%s cdp_url=%s", contracts.ProductName, Version, *addr, cfg.BrowserMode, cfg.CDPURL)

	deps, reg, cleanup := bootstrap(ctx, cfg)
	defer cleanup()

	proto := mcphttp.New(mcphttp.Config{
		Addr:           *addr,
		Token:          cfg.HTTPToken,
		Tokens:         cfg.Tokens,
		TLSCert:        cfg.TLSCert,
		TLSKey:         cfg.TLSKey,
		AllowLocalhost: cfg.AllowLocalhost,
		IdleTTL:        time.Duration(cfg.WorkspaceIdleMinutes) * time.Minute,
		Limits:         limitsPkg.New(cfg.MaxRequestsPerMinute, cfg.MaxConcurrent),
		Record:         cfg.Record,
	})
	if err := reg.Add(ctx, proto, deps); err != nil {
		log.Fatalf("HTTP server error: %v", err)
	}

	scheme := "http"
	if cfg.TLSCert != "" {
		scheme = "https"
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
		Stealth:     cfg.Stealth,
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

func runDoctor(args []string) {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	configPath := fs.String("config", "", "path to config file (default config.yaml if present)")
	checkBrowser := fs.Bool("browser", false, "launch/check the browser and open a disposable about:blank tab")
	_ = fs.Parse(args)

	cfg, err := loadConfig(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "doctor: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("%s doctor\n  config: valid\n  browser mode: %s\n", contracts.ProductName, cfg.Mode)
	if !*checkBrowser {
		fmt.Println("  browser connection: not tested; run with --browser for a disposable about:blank check")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := probeBrowser(ctx, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "doctor: browser check failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  browser connection: passed (opened and closed about:blank)")
}

func printHelp() {
	fmt.Print(contracts.ProductName + ` — the web, in your agent's hands

Start the daemon once, then drive the web with simple commands:

  openwebhands serve                 start the daemon (owns the browser session)
  openwebhands mcp-http [--addr 127.0.0.1:8080]   serve MCP over HTTP (loopback by default)
  openwebhands doctor [--browser]    validate config; optionally test a disposable browser tab
  openwebhands healthcheck           probe the local /healthz (for containers)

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
  openwebhands ask "<question>"      hand control to a human (2FA, CAPTCHA)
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
