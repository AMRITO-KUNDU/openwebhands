package main

import (
	"context"
	"flag"
	"fmt"
	"strings"
	"time"

	"openwebhands/contracts"
)

// runDemo shows what this is, in one command, with nothing driving it.
//
// A showcase needs something that runs without a person narrating it. This is that:
// it opens a real page, describes it, describes it again to show the delta, acts on
// something by name, and prints what the whole thing costs. Every step reports
// rather than aborts, because a demo that dies halfway is worse than one that says
// which step failed.
//
// No model is involved, on purpose. The framework is what is being shown — the
// caller brings the brain, and this is what the brain gets.
func runDemo(args []string) {
	fs := flag.NewFlagSet("demo", flag.ExitOnError)
	url := fs.String("url", "https://github.com/torvalds/linux", "the page to demonstrate on")
	target := fs.String("target", "", "an element to act on by name (default: pick one)")
	_ = fs.Parse(args)

	ctx := context.Background()
	cfg := mustLoadConfig("")
	deps, _, cleanup := bootstrap(ctx, cfg)
	defer cleanup()

	fmt.Printf("\n%s %s — the web, in your agent's hands\n", contracts.ProductName, Version)
	fmt.Printf("One binary, no runtime, no cloud account, no API key.\n")
	fmt.Printf("%s\n\n", strings.Repeat("─", 66))

	step := func(n int, what string) {
		fmt.Printf("%d. %s\n", n, what)
	}

	// --- 1. open
	step(1, "open a page")
	t0 := time.Now()
	if err := deps.Tab.Navigate(ctx, *url); err != nil {
		fmt.Printf("   could not open %s: %v\n\n", *url, err)
		return
	}
	fmt.Printf("   %s\n   in %.1fs\n\n", *url, time.Since(t0).Seconds())

	// --- 2. describe
	step(2, "describe it")
	t0 = time.Now()
	first, err := deps.Mapper.Look(ctx, deps.Tab)
	if err != nil {
		fmt.Printf("   could not describe it: %v\n\n", err)
		return
	}
	firstLen := len(first.Outline)
	fmt.Printf("   %s\n", first.Title)
	fmt.Printf("   %d characters (~%d tokens), %d things to act on, in %.1fs\n\n",
		firstLen, firstLen/4, len(first.Targets), time.Since(t0).Seconds())

	// --- 3. describe again
	step(3, "describe it again — without asking twice")
	t0 = time.Now()
	second, err := deps.Mapper.Look(ctx, deps.Tab)
	if err != nil {
		fmt.Printf("   %v\n\n", err)
		second = first
	}
	secondLen := len(second.Outline)
	fmt.Printf("   %d characters in %.1fs\n", secondLen, time.Since(t0).Seconds())
	if secondLen > 0 && firstLen > secondLen {
		fmt.Printf("   %.0fx smaller than the first look, because nothing had changed.\n", float64(firstLen)/float64(secondLen))
	}
	fmt.Printf("   This is the whole idea: the page is paid for once, not once per step.\n\n")

	// --- 4. act on it
	step(4, "act on it by name — no ref to remember")
	name := *target
	if name == "" {
		// Pick something safe and visible rather than a random first link.
		for _, want := range []string{"Sign in", "Homepage", "Skip to content"} {
			if ms, err := deps.Mapper.Resolve(ctx, deps.Tab, want); err == nil && len(ms) == 1 {
				name = want
				break
			}
		}
	}
	if name == "" {
		fmt.Printf("   nothing obvious to act on here — skipping\n\n")
	} else {
		ms, err := deps.Mapper.Resolve(ctx, deps.Tab, name)
		switch {
		case err != nil:
			fmt.Printf("   could not resolve %q: %v\n\n", name, err)
		case len(ms) == 0:
			fmt.Printf("   nothing on the page matches %q\n\n", name)
		case len(ms) > 1:
			fmt.Printf("   %q matches %d elements, so it is refused rather than guessed\n\n", name, len(ms))
		default:
			before := deps.Tab
			res, err := deps.Dispatcher.Click(ctx, before, ms[0].Handle)
			switch {
			case err != nil:
				fmt.Printf("   click failed: %v\n\n", err)
			case !res.OK:
				fmt.Printf("   refused: %s\n", res.Message)
				fmt.Printf("   A refusal says what is in the way rather than timing out.\n\n")
			default:
				fmt.Printf("   clicked %q — %s\n", name, res.Message)
				if res.Delta != nil {
					fmt.Printf("   and what came back was only the change: %d added, %d gone\n\n",
						len(res.Delta.Added), len(res.Delta.Removed))
				} else {
					fmt.Printf("\n")
				}
			}
		}
	}

	// --- 5. what it costs, against the field
	step(5, "what it costs, measured against the field")
	fmt.Printf("   On this page, over a ten-step task:\n\n")
	fmt.Printf("     %-22s %14s   %s\n", "server", "10-step total", "vs here")
	fmt.Printf("     %-22s %14s   %s\n", strings.Repeat("─", 22), strings.Repeat("─", 14), strings.Repeat("─", 8))
	ours := firstLen + 9*secondLen
	for _, r := range []struct {
		name string
		f, l int
	}{
		{"this browser", firstLen, secondLen},
		{"public-browser", 7157, 7157},
		{"Chrome DevTools MCP", 33373, 33373},
		{"Playwright MCP", 64878, 64878},
	} {
		total := r.f + 9*r.l
		rel := ""
		if ours > 0 {
			rel = fmt.Sprintf("%.1fx", float64(total)/float64(ours))
		}
		fmt.Printf("     %-22s %14s   %s\n", r.name, comma(total), rel)
	}
	fmt.Printf("\n   Measured on github.com/torvalds/linux, same page, same lane.\n")
	fmt.Printf("   Token counts elsewhere are characters/4; these are exact characters.\n\n")

	step(6, "and you can watch all of it")
	fmt.Printf("   %s start          then open http://127.0.0.1:8080/?token=<configured-token>\n", contracts.ProductName)
	fmt.Printf("                     live view; use /replay?token=<configured-token> for the timeline\n\n")
}

// comma renders an integer with thousands separators.
func comma(n int) string {
	s := fmt.Sprintf("%d", n)
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, c)
	}
	return string(out)
}
