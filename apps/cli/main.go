package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"openwebhands/contracts"
	mcp "openwebhands/plugins/protocol-mcp"
	stagehand "openwebhands/sdk"
)

// The binary does four things: serve MCP, write a config, diagnose a machine,
// and say what version it is.

func main() {
	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "mcp", "serve":
			runMCP(args[1:])
			return
		case "doctor":
			runDoctor(args[1:])
			return
		case "init":
			runInit(args[1:])
			return
		case "version", "--version", "-v":
			fmt.Printf("%s %s\n", contracts.ProductName, stagehand.Version)
			return
		case "help", "-h", "--help":
			printHelp()
			return
		}
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		printHelp()
		os.Exit(2)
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
	surface := fs.String("surface", "full", "which tools to present: full, or facade for Stagehand's three (run, snapshot, screenshot)")
	_ = fs.Parse(args)

	cfg := mustLoadConfig(*configPath)
	ctx := context.Background()

	browser, err := stagehand.LaunchLocalBrowser(ctx, cfg.launchOptions())
	if err != nil {
		log.Fatalf("start: %v", err)
	}
	defer func() { _ = browser.Close(context.Background()) }()

	client, err := stagehand.Create(ctx, cfg.createOptions(browser))
	if err != nil {
		log.Fatalf("start: %v", err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	options := []mcp.Option{mcp.WithAllowCode(cfg.AllowCode)}
	switch *surface {
	case "facade":
		options = append(options, mcp.WithSurface(mcp.SurfaceFacade))
	case "", "full":
	default:
		log.Fatalf("unknown -surface %q (use full or facade)", *surface)
	}

	log.Printf("%s %s — mcp over stdio (surface: %s, code mode: %t)", contracts.ProductName, stagehand.Version, *surface, cfg.AllowCode)
	if err := mcp.New(client, options...).Start(ctx); err != nil {
		log.Fatalf("mcp: %v", err)
	}
}

// runInit writes a starter config and nothing else.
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

func printHelp() {
	fmt.Print(contracts.ProductName + ` — a browser for agents

  openwebhands                    serve MCP over stdio (the default)
  openwebhands mcp [--config F]   the same, named explicitly
  openwebhands doctor             check the browser and the tools on this machine
  openwebhands init [--force]     write a starter config.yaml
  openwebhands version            print the version

Tools served: act, observe, extract, goto, locator, screenshot, page.

There is no command per action: an agent drives this over MCP.
`)
}
