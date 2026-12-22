// Command demo drives a real browser through the Client surface, printing each
// step so it can be read out loud.
//
//	go run ./apps/demo            # headless, the default
//	go run ./apps/demo -show      # with a visible window
//
// It serves its own page from this process, so it needs no network, no account and
// no model key: everything on screen happens against the browser on this machine.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

func main() {
	show := flag.Bool("show", false, "run with a visible browser window")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// The page under test, served from here: a small shop with a form and a table.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Demo", "openwebhands")
		_, _ = w.Write([]byte(shopPage))
	}))
	defer server.Close()

	step("launch", "one static binary, no Node, no extension")
	browser, err := openwebhands.LaunchLocalBrowser(ctx, &openwebhands.LocalBrowserLaunchOptions{
		Headless: !*show,
	})
	must(err)
	defer func() { _ = browser.Close(context.Background()) }()

	client, err := openwebhands.Create(ctx, openwebhands.CreateOptions{Browser: browser})
	must(err)
	defer func() { _ = client.Close(context.Background()) }()

	contexts, err := browser.Context()
	must(err)
	pages, err := contexts.Pages(ctx)
	must(err)
	page := pages[0]

	step("goto", "Page.Goto returns the real response")
	response, err := page.Goto(ctx, server.URL, nil)
	must(err)
	if response != nil {
		fmt.Printf("   status %d %s · %d headers · X-Demo: %s\n",
			response.Status(), response.StatusText(), len(response.Headers()), response.Headers()["X-Demo"])
	}

	step("snapshot", "Page.Snapshot prints the reference tree format")
	tree, err := page.Snapshot(ctx, nil)
	must(err)
	fmt.Println(indent(tree.FormattedTree, "   "))

	step("run", "act by the id the snapshot printed")
	var addToCart string
	for id, selector := range tree.XPathMap {
		if strings.Contains(tree.FormattedTree, "["+id+"] button: Add to cart") {
			addToCart = selector
			fmt.Printf("   id %s resolves to %s\n", id, selector)
		}
	}
	if addToCart == "" {
		fmt.Println("   (the cart button is not on the page)")
	} else {
		must(page.Locator(addToCart).Click(ctx, nil))
		clicked, _ := page.Evaluate(ctx, "window.__cart || 0")
		fmt.Printf("   cart is now %s\n", clicked)
	}

	step("observe", "Client.Observe returns Action[]")
	observed, err := client.Observe(ctx, nil, nil)
	must(err)
	printJSON(observed)

	step("act", "Client.Act takes a sentence")
	result, err := client.Act(ctx, openwebhands.ActInstruction("fill the email with demo@example.com"), nil)
	must(err)
	printJSON(result)

	step("code", "a script, for what a sequence of clicks cannot express")
	code, err := page.RunCode(ctx, `
		const rows = await page.locator("tbody tr").count();
		let total = 0;
		for (let i = 0; i < rows; i++) {
			const cell = page.locator("tbody tr").nth(i).locator("td").nth(1);
			total += Number((await cell.textContent()).trim());
		}
		console.log("summed", rows, "rows");
		return { rows, total };
	`, nil)
	must(err)
	printJSON(code.Value)
	for _, line := range code.Logs {
		fmt.Printf("   console: %s\n", line)
	}

	step("extract", "Extract[T] reads a schema off the page")
	type Entry struct {
		Email string `json:"Email"`
	}
	extracted, err := openwebhands.Extract[Entry](ctx, client, "the email that was entered", nil)
	must(err)
	printJSON(extracted)

	step("pdf", "Page.PDF, because a browser is more than clicks")
	pdf, err := page.PDF(ctx, &openwebhands.PagePDFOptions{})
	must(err)
	fmt.Printf("   %d bytes, starts with %q\n", len(pdf), string(pdf[:5]))

	fmt.Println()
	fmt.Println("done — every step above ran against a real browser on this machine.")
}

const shopPage = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Demo shop</title></head>
<body>
  <h1>Your order</h1>
  <label for="email">Email</label>
  <input id="email" name="email" type="email" placeholder="you@example.com">
  <button id="cart" onclick="window.__cart = (window.__cart || 0) + 1">Add to cart</button>
  <table>
    <thead><tr><th>Item</th><th>Price</th></tr></thead>
    <tbody>
      <tr><td>Hosting</td><td>12</td></tr>
      <tr><td>Domain</td><td>30</td></tr>
      <tr><td>Certificate</td><td>9</td></tr>
    </tbody>
  </table>
</body>
</html>`

func step(name, what string) {
	fmt.Printf("\n%s — %s\n", strings.ToUpper(name), what)
}

func indent(text, prefix string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}

func printJSON(value any) {
	encoded, err := json.MarshalIndent(value, "   ", "  ")
	if err != nil {
		fmt.Printf("   %v\n", value)
		return
	}
	fmt.Println("   " + strings.ReplaceAll(string(encoded), "\n", "\n   "))
}

func must(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "\ndemo stopped: %v\n", err)
		os.Exit(1)
	}
}
