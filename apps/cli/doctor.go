package main

import (
	"context"
	"flag"
	"fmt"
	"os/exec"

	"openwebhands/contracts"
	stagehand "openwebhands/sdk"
)

// runDoctor answers one question: will this work on this machine?
//
// It launches the real browser and reads a real page with a real button and a
// real input, because "the binary starts" proves almost nothing — the failure
// that matters is a driver that launches and then cannot see the page.
func runDoctor(args []string) {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	configPath := fs.String("config", "", "path to config file")
	_ = fs.Parse(args)

	cfg := mustLoadConfig(*configPath)

	fmt.Printf("%s %s\n\n", contracts.ProductName, stagehand.Version)
	fmt.Printf("  env        %s\n", cfg.Env)
	fmt.Printf("  mode       %s\n", cfg.Mode)
	fmt.Printf("  cdp_url    %s\n", cfg.CDPURL)
	fmt.Printf("  headless   %t\n", cfg.Headless)
	fmt.Printf("  max_elements %d\n", cfg.MaxElements)

	found := ""
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			found = p
			break
		}
	}
	if found == "" {
		fmt.Println("\n  browser    not found on PATH — install Chrome or Chromium")
	} else {
		fmt.Printf("\n  browser    %s\n", found)
	}

	fmt.Println("\nlaunching the browser and reading a page...")
	ctx := context.Background()
	sh := stagehand.New(cfg.options()...)
	if err := sh.Init(ctx); err != nil {
		fmt.Printf("  FAILED: %v\n", err)
		return
	}
	defer func() { _ = sh.Close(context.Background()) }()

	page := sh.Page()
	if err := page.Goto(ctx, "about:blank"); err != nil {
		fmt.Printf("  FAILED to open a page: %v\n", err)
		return
	}
	// A page with one button and one input: enough to prove the snapshot found
	// both, with the XPath that will be handed back to an action.
	if _, err := page.Evaluate(ctx, `(() => { document.body.innerHTML = '<button>Sign in</button><input aria-label="Email">'; return "ok"; })()`); err != nil {
		fmt.Printf("  FAILED to write the test page: %v\n", err)
		return
	}
	snap, err := page.Snapshot(ctx)
	if err != nil {
		fmt.Printf("  FAILED to read the page: %v\n", err)
		return
	}
	fmt.Printf("  ok — %d actions found\n", len(snap.Actions))
	for _, a := range snap.Actions {
		fmt.Printf("       %s  %s  %s\n", a.Method, a.Description, a.Selector)
	}
	fmt.Printf("\n  plugins    %v\n", sh.Plugins())

	if len(snap.Actions) < 2 {
		fmt.Println("\n  WARNING: expected a button and an input; the snapshot missed one.")
	}
}
