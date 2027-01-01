package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	httpapi "github.com/AMRITO-KUNDU/openwebhands/plugins/protocol-http"
	mcp "github.com/AMRITO-KUNDU/openwebhands/plugins/protocol-mcp"
	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

// The binary does five things: serve HTTP, serve MCP, write a config, diagnose a
// machine, and say what version it is.
//
// Two transports, one engine. `serve` is the daemon any language can call with
// curl; `mcp` is the same browser spoken as MCP for an agent that already speaks
// it. Neither needs a key, an account or a model.

func main() {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "agent" {
		_ = os.Setenv("OPENWEBHANDS_OBSERVE", "1")
		args = args[1:]
		if len(args) == 0 {
			args = []string{"mcp"}
		}
	}
	if len(args) > 0 {
		switch args[0] {
		case "_cli-daemon":
			if err := serveAgentDaemon(args[1:]); err != nil {
				log.Fatal(err)
			}
			return
		case "mcp":
			runMCP(args[1:])
			return
		case "serve":
			runServe(args[1:])
			return
		case "init":
			runInit(args[1:])
			return
		case "doctor":
			runDoctor(args[1:])
			return
		case "instructions", "prompt":
			fmt.Println(mcp.AgentInstructions)
			return
		case "version", "--version", "-v":
			fmt.Printf("%s %s\n", contracts.ProductName, openwebhands.Version)
			return
		case "help", "-h", "--help":
			printHelp()
			return
		}
		if err := runAgentCLI(args); err != nil {
			if _, reported := err.(*batchReportedError); !reported {
				printCLIError(err, wantsJSON(args))
			}
			os.Exit(1)
		}
		return
	}
	runMCP(nil)
}

// runMCP serves MCP over stdio, the default and only transport.
//
// Nothing may be written to stdout except the protocol: a stray log line there
// corrupts the JSON-RPC stream and the client hangs. log writes to stderr.
func runMCP(args []string) {
	fs := flag.NewFlagSet("mcp", flag.ExitOnError)
	configPath := fs.String("config", "", "path to config file (default config.yaml if present)")
	_ = fs.Parse(args)

	cfg := mustLoadConfig(*configPath)
	ctx := context.Background()

	browser, err := openwebhands.LaunchLocalBrowser(ctx, cfg.launchOptions())
	if err != nil {
		log.Fatalf("start: %v", err)
	}
	defer func() { _ = browser.Close(context.Background()) }()

	client, err := openwebhands.Create(ctx, cfg.createOptions(browser))
	if err != nil {
		log.Fatalf("start: %v", err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	log.Printf("%s %s — mcp over stdio (code mode: %t)", contracts.ProductName, openwebhands.Version, cfg.AllowCode)
	observe := os.Getenv("OPENWEBHANDS_OBSERVE")
	if err := mcp.New(client, mcp.WithAllowCode(cfg.AllowCode), mcp.WithObserveDefault(observe == "1" || observe == "true")).Start(ctx); err != nil {
		log.Fatalf("mcp: %v", err)
	}
}

func runInit(args []string) {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	force := fs.Bool("force", false, "overwrite an existing config.yaml")
	_ = fs.Parse(args)

	if _, err := os.Stat("config.yaml"); err == nil && !*force {
		fmt.Println("config.yaml already exists — left alone (use --force to overwrite)")
		return
	}

	starter := `# ` + contracts.ProductName + ` configuration.
#
# Environment variables override this file. Every key below is read.

# LocalBrowserLaunchOptions

# The Chrome or Chromium to launch. Empty finds one on PATH.
executable_path: ""
headless: true
# A persistent profile keeps logins across restarts. Empty is a fresh profile.
user_data_dir: ""
# Extra Chrome flags, e.g. ["no-sandbox"] in a container.
args: []
# One upstream proxy. Empty is a direct connection.
proxy_server: ""

# CreateOptions

# How long one act/observe/extract call may take.
dom_settle_timeout_ms: 45000

# Whether an agent may run a script for work a sequence of clicks cannot express.
# The simple actions (click, fill, select, press, ...) are always allowed.
allow_code: true
`
	if err := os.WriteFile("config.yaml", []byte(starter), 0o600); err != nil {
		log.Fatalf("writing config.yaml: %v", err)
	}
	fmt.Println("wrote config.yaml (mode 0600)")
	fmt.Println()
	fmt.Println("next:")
	fmt.Println("  openwebhands doctor      check the browser and the tools on this machine")
	fmt.Println("  openwebhands             serve MCP over stdio (what an agent runs)")
}

// runServe is the daemon: one browser, kept alive, reachable over HTTP from any
// language.
//
// It is the answer to "how do I use this from Python" that does not involve a
// second SDK to install or a protocol to learn. `--stdio` keeps the old meaning of
// this verb, which was MCP, so a script written against it still runs.
func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	configPath := fs.String("config", "", "path to config file (default config.yaml if present)")
	addr := fs.String("addr", httpapi.DefaultAddr, "address to listen on")
	stdio := fs.Bool("stdio", false, "serve MCP over stdio instead of HTTP")
	headed := fs.Bool("headed", false, "show the browser window")
	profile := fs.String("user-data-dir", "", "Chrome profile directory; keeps logins across restarts")
	allowCode := fs.Bool("allow-code", true, "allow page scripts and evaluation")
	insecure := fs.Bool("insecure-local-http", false, "allow anonymous loopback HTTP (unsafe compatibility mode)")
	_ = fs.Parse(args)

	if *stdio {
		forwarded := []string{}
		if *configPath != "" {
			forwarded = append(forwarded, "-config", *configPath)
		}
		runMCP(forwarded)
		return
	}

	cfg := mustLoadConfig(*configPath)
	if *profile != "" {
		cfg.UserDataDir = *profile
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server := httpapi.New(httpapi.Options{
		Addr:               *addr,
		HTTPToken:          os.Getenv("OPENWEBHANDS_HTTP_TOKEN"),
		InsecureLocalHTTP:  *insecure,
		Headless:           cfg.Headless && !*headed,
		UserDataDir:        cfg.UserDataDir,
		ExecutablePath:     cfg.ExecutablePath,
		Args:               cfg.Args,
		ProxyServer:        cfg.ProxyServer,
		DOMSettleTimeoutMS: cfg.DOMSettleTimeoutMS,
		AllowCode:          cfg.AllowCode && *allowCode,
	})

	fmt.Fprintf(os.Stderr, "%s %s — http on http://%s\n", contracts.ProductName, openwebhands.Version, *addr)
	fmt.Fprintf(os.Stderr, "Use Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN on HTTP requests.\n")

	if err := server.Start(ctx); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

func printHelp() {
	fmt.Print(contracts.ProductName + ` — a browser for agents

  openwebhands open [url]         open a page (starts a private browser session)
  openwebhands snapshot [-i]      read accessible controls and their refs
  openwebhands click <selector|ref> click one control, e.g. @e2 or #submit
  openwebhands fill <ref> <text>  fill a control
  openwebhands press <key>        send a key to the focused element
  openwebhands get text|title|url read the active page
  openwebhands read [url] --markdown --main  read clean document Markdown
  openwebhands find role button click --name Submit
  openwebhands is visible <selector> inspect element state
  openwebhands screenshot <path> capture a PNG
  openwebhands close [--all]     close persistent browser session(s)
  openwebhands session [list|info] inspect local sessions

  More: dblclick, focus, type, hover, check, uncheck, select, scroll, back, forward, reload, eval, pdf, upload, download, drag, read.
  Advanced: frame, set viewport|geo|offline|headers|media, mouse, keydown, keyup,
  cookies, storage, state save|load, console, errors, network requests|route|unroute, highlight, connect, batch.
  Snapshot flags: -i, -c, -d N, -s CSS, --delta, --full.
  Tab commands: tab list|new|select|close. Wait: wait <ms> or wait --url <substring>.
  Global flags: --session NAME, --headed, --config PATH, --json, --observe.
  --observe returns the action result and fresh snapshot/diff in one command.
  --observe-filter TEXT --observe-context N --observe-wait-ms N return a focused result after an action.
  agent <command> enables observations by default; agent alone starts MCP.
  --expect-text TEXT / --expect-url PART verify caller-supplied conditions.
  verify --expect-text TEXT checks current state without acting.
  connect [auto|port|CDP URL] [page-url] opens an optional new tab in existing Chrome.

  openwebhands serve              serve authenticated loopback HTTP (set OPENWEBHANDS_HTTP_TOKEN)
  openwebhands mcp                serve MCP over stdio (what an agent runs)
  openwebhands doctor             check the browser and the tools on this machine
  openwebhands init [--force]     write a starter config.yaml
  openwebhands version            print the version

  serve flags: --addr, --headed, --user-data-dir, --allow-code, --stdio, --config

MCP tools served: run, snapshot, screenshot.
HTTP endpoints: /health, /v1/goto, /v1/snapshot, /v1/run, /v1/inspect, /v1/extract,
/v1/evaluate, /v1/text, /v1/screenshot, /v1/pdf, /v1/sessions.

No key, no account, no model: the caller is the model.
`)
}
