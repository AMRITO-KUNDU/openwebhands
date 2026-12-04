package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"os"


	"openwebhands/contracts"
	"openwebhands/kernel"
	browser "openwebhands/plugins/browser-cdp"
	extension "openwebhands/plugins/browser-extension"
	dispatcher "openwebhands/plugins/dispatcher-default"
	mapper "openwebhands/plugins/mapper-zerodom"
	events "openwebhands/plugins/observer-events"
	observer "openwebhands/plugins/observer-network"
	mcp "openwebhands/plugins/protocol-mcp"
	"openwebhands/plugins/record"
	session "openwebhands/plugins/session-state"
)

// Version is overridden at build time via -ldflags "-X main.Version=...".
var Version = "dev"

// Config holds the application configuration. Precedence:
// built-in defaults < config file < environment variables.


// fileConfig mirrors config.yaml. Every field is a pointer so that a key which
// is absent stays distinguishable from one set to its zero value — "no opinion"
// versus "explicitly off".

// applyFile reads config.yaml over the defaults. A real YAML parser does the
// reading now: the hand-rolled line splitter this replaces could not tell a
// quoted value from a trailing comment without a special case for each, and it
// had already missed a key — the shipped file says `proxy_url`, while the parser
// looked for `proxy`, so a proxy set in the file silently did nothing.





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
		case "extension":
			runExtension(args[1:])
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
		}
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		printHelp()
		os.Exit(2)
	}
	runMCP()
}

// newDispatcher wires the action plugins to a mapper's handle map.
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


// workspacePool builds one workspace per client id. HTTP tenant keys receive
// isolated browser contexts; local MCP sessions keep default-profile tabs.

// Release frees a client's workspace and closes its tab.
// Reap closes workspaces idle for longer than idleFor and returns how many it
// released. Without it a long-running daemon leaks a tab and a mapper for every
// client that ever connected — the failure that only shows up in production.
// Len reports how many workspaces are live.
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
		ExtraArgs:   cfg.BrowserArgs,
	}); err != nil {
		log.Fatalf("failed to configure browser: %v", err)
	}
	recorderInst := record.New()

	tab, err := browserInst.NewTab(ctx)
	if err != nil {
		log.Fatalf("failed to create tab: %v", err)
	}

	mapperInst := mapper.NewZeroDOMMapper()
	dispatcher := newDispatcher(mapperInst)

	deps := kernel.Dependencies{
		Browser:    browserInst,
		Mapper:     mapperInst,
		Dispatcher: dispatcher,
		Tab:        tab,
		Bus:        bus,
	}

	sess := &session.SessionState{}
	eventsObs := &events.Observer{}
	obs := &observer.NetworkObserver{}

	// Publish the capabilities other plugins consume before anything starts.
	deps.Session = sess
	deps.Observer = eventsObs
	deps.Recorder = recorderInst

	// Every capability starts through one path, in order, and stops in reverse.
	reg := kernel.NewRegistry(sess, eventsObs, obs)
	if err := reg.Start(ctx, deps); err != nil {
		log.Fatalf("plugin startup: %v", err)
	}

	// Reap idle workspaces: a long-running daemon must not leak a tab and a
	// mapper for every client that ever connected.
	cleanup := func() {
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
		ExtraArgs:   cfg.BrowserArgs,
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

  openwebhands                       serve MCP over stdio (the default)
  openwebhands extension             serve MCP against the browser you already
                                     have open, through the extension
  openwebhands doctor [--browser] [--client ID] [--print] [--yes]
                                     diagnose local setup
  openwebhands init                  write a starter config.yaml
  openwebhands version               print the version

There is no command per action: an agent drives this over MCP.`)
}
