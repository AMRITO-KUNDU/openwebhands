package main

import (
	"context"
	"flag"
	"fmt"
	"os/exec"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

// runDoctor answers one question: will this work on this machine?
//
// It launches the real browser and drives a real page, because "the binary
// starts" proves almost nothing — the failure that matters is a driver that
// launches and then cannot see the page.
func runDoctor(args []string) {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	configPath := fs.String("config", "", "path to config file")
	_ = fs.Parse(args)

	cfg := mustLoadConfig(*configPath)

	fmt.Printf("%s %s\n\n", contracts.ProductName, openwebhands.Version)
	fmt.Printf("  headless              %t\n", cfg.Headless)
	fmt.Printf("  executable_path       %s\n", orDefault(cfg.ExecutablePath, "(found on PATH)"))
	fmt.Printf("  user_data_dir         %s\n", orDefault(cfg.UserDataDir, "(fresh profile)"))
	fmt.Printf("  dom_settle_timeout_ms %d\n", cfg.DOMSettleTimeoutMS)

	found := cfg.ExecutablePath
	if found == "" {
		for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
			if p, err := exec.LookPath(name); err == nil {
				found = p
				break
			}
		}
	}
	if found == "" {
		fmt.Println("\n  browser               not found — install Chrome or Chromium, or set executable_path")
	} else {
		fmt.Printf("\n  browser               %s\n", found)
	}

	fmt.Println("\nlaunching the browser and driving a page...")
	ctx := context.Background()
	browser, err := openwebhands.LaunchLocalBrowser(ctx, cfg.launchOptions())
	if err != nil {
		fmt.Printf("  FAILED: %v\n", err)
		return
	}
	defer func() { _ = browser.Close(context.Background()) }()

	client, err := openwebhands.Create(ctx, cfg.createOptions(browser))
	if err != nil {
		fmt.Printf("  FAILED: %v\n", err)
		return
	}
	defer func() { _ = client.Close(context.Background()) }()

	bctx, err := browser.Context()
	if err != nil {
		fmt.Printf("  FAILED: %v\n", err)
		return
	}
	pages, err := bctx.Pages(ctx)
	if err != nil || len(pages) == 0 {
		fmt.Printf("  FAILED to open a page: %v\n", err)
		return
	}
	page := pages[0]

	if _, err := page.Goto(ctx, "about:blank", nil); err != nil {
		fmt.Printf("  FAILED to navigate: %v\n", err)
		return
	}
	// A page with one button and one input: enough to prove the snapshot found
	// both, and that the XPath it returns resolves back to the element.
	if _, err := page.Evaluate(ctx, `(() => { document.body.innerHTML = '<button>Sign in</button><input aria-label="Email">'; return "ok"; })()`); err != nil {
		fmt.Printf("  FAILED to write the test page: %v\n", err)
		return
	}

	observed, err := client.Observe(ctx, nil, nil)
	if err != nil {
		fmt.Printf("  FAILED to read the page: %v\n", err)
		return
	}
	fmt.Printf("  ok — %d actions found\n", len(observed.Data))
	for _, a := range observed.Data {
		method := ""
		if a.Method != "" {
			method = a.Method
		}
		fmt.Printf("       %-6s %-22s %s\n", method, a.Description, a.Selector)
	}

	instruction := "click the Sign in button"
	acted, err := client.Act(ctx, openwebhands.ActInstruction(instruction), nil)
	if err != nil {
		fmt.Printf("  FAILED to act: %v\n", err)
		return
	}
	fmt.Printf("  ok — act: %s\n", acted.Data.Message)

	if len(observed.Data) < 2 {
		fmt.Println("\n  WARNING: expected a button and an input; the snapshot missed one.")
	}
}

func orDefault(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
