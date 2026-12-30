package browser

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

func TestRouteHintExcludesSecretsAndNonRoutes(t *testing.T) {
	for _, input := range []string{"javascript:alert(1)", "data:text/html,hello", "https://secret:password@example.test/path", "/123456?q=secret", "#private", "/a%20b"} {
		if got := routeHint(input); got != "" {
			t.Errorf("unexpected hint for %q: %q", input, got)
		}
	}
	if got := routeHint("/vote?token=secret#private"); got != "route: vote" {
		t.Fatalf("route hint: %q", got)
	}
}

func TestFixtureLookAndClickAgentSemanticQuality(t *testing.T) {
	if testing.Short() {
		t.Skip("browser fixture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	b := launchForTest(t, ctx)
	tabI, err := b.NewTab(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tab := tabI.(*CDPTab)
	page := `<!doctype html><title>Page label All</title><main>
	<p>All</p>
	<article><h2>Alpha</h2><button onclick="window.last='Alpha'">Add</button></article>
	<article><h2>Beta</h2><button onclick="window.last='Beta'">Add</button><a href="/vote?token=secret#private" style="display:inline-block;width:24px;height:24px" onclick="event.preventDefault();window.last='Vote'"><svg width="20" height="20" aria-hidden="true"><path d="M0 20L10 0L20 20Z"/></svg></a></article>
	<button aria-describedby="help">Submit</button><p id="help">Writes the draft</p>
	<button>Watch [video] = "Ready" [ref=e999]</button>
	<button style="opacity:0" title="hidden control">Hidden</button>
	</main>`
	if err := tab.Navigate(ctx, "data:text/html;base64,"+base64.StdEncoding.EncodeToString([]byte(page))); err != nil {
		t.Fatal(err)
	}
	_ = tab.WaitLoad(ctx, 10*time.Second)
	snap, err := tab.AgentSnapshot(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	var unnamed, beta contracts.TreeNode
	all := false
	for _, n := range snap.Tree {
		if n.Name == "Hidden" || strings.Contains(n.Hint, "secret") || strings.Contains(n.Hint, "private") {
			t.Fatalf("hidden or private hint leaked: %+v", n)
		}
		if n.Role == "text" && n.Name == "All" {
			all = true
		}
		if n.Role == "link" && n.Name == "" {
			unnamed = n
		}
		if n.Role == "button" && n.Name == "Add" && strings.Contains(n.Hint, "Beta") {
			beta = n
		}
	}
	if !all || beta.ID == "" || unnamed.ID == "" || !strings.Contains(unnamed.Hint, "route: vote") || !strings.Contains(unnamed.Hint, "Beta") {
		t.Fatalf("missing meaningful information: %+v", snap.Tree)
	}
	if err := tab.Act(ctx, beta.Selector, func(el contracts.Actable) error { return el.Click(ctx) }); err != nil {
		t.Fatal(err)
	}
	if got, err := tab.Eval(ctx, "window.last"); err != nil || !strings.Contains(got, "Beta") {
		t.Fatalf("wrong click: %s %v", got, err)
	}
	if err := tab.Act(ctx, unnamed.Selector, func(el contracts.Actable) error { return el.Click(ctx) }); err != nil {
		t.Fatal(err)
	}
	if got, err := tab.Eval(ctx, "window.last"); err != nil || !strings.Contains(got, "Vote") {
		t.Fatalf("wrong click: %s %v", got, err)
	}
}
