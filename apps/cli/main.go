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
// and say what version it is. There is no verb per action — an agent drives the
// browser through the tools, and a person configures it once.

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
	_ = fs.Parse(args)

	cfg := mustLoadConfig(*configPath)
	ctx := context.Background()

	sh := stagehand.New(cfg.options()...)
	if err := sh.Init(ctx); err != nil {
		log.Fatalf("start: %v", err)
	}
	defer func() { _ = sh.Close(context.Background()) }()

	log.Printf("%s %s — mcp over stdio, mode=%s env=%s", contracts.ProductName, stagehand.Version, cfg.Mode, cfg.Env)
	if err := mcp.New(sh).Start(ctx); err != nil {
		log.Fatalf("mcp: %v", err)
	}
}

// runInit writes a starter config and nothing else. It used to also mint a
// bearer token for an HTTP transport that does not exist; a file that promises a
// transport, a token and a quota is a file that lies on first contact.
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

# Where the browser runs. LOCAL is the only supported value in this build.
env: LOCAL

# launch = own a browser; attach = drive one already running at cdp_url.
mode: launch
cdp_url: ws://127.0.0.1:9222
headless: true

# A persistent profile keeps logins across restarts. Empty is a fresh profile.
profile: ""

# Optional: one fixed egress proxy, and a user-agent override.
proxy_url: ""
user_agent: ""

# Extra browser flags, e.g. ["no-sandbox"] in a container.
browser_args: []

# Limits: elements kept per snapshot, and milliseconds allowed per call.
max_elements: 400
timeout_ms: 45000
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
  openwebhands doctor             check the browser, the tools and the plugins
  openwebhands init [--force]     write a starter config.yaml
  openwebhands version            print the version

Tools served: act, observe, extract, agent, page, screenshot.

There is no command per action: an agent drives this over MCP.
`)
}
