package openwebhands_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A screenshot answers four questions a plain tree cannot: where is it, how big,
// what state, and what is on top of it. The snapshot answers all four, so an agent
// does not need the picture.

func TestSnapshotSaysWhatAScreenshotWould(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<style>
			.banner{position:fixed;top:0;left:0;right:0;height:200px;z-index:9}
		</style>
		<div class="banner">Cookies</div>
		<main>
		  <h1>Invoices</h1>
		  <a href="/invoices">Invoices</a>
		  <form>
		    <label for="email">Billing email</label>
		    <input id="email" type="email" value="billing@acme.test" required>
		    <button type="button" disabled>Cancel</button>
		  </form>
		</main>`))
	}))
	defer host.Close()
	if _, err := page.Goto(ctx, host.URL, nil); err != nil {
		t.Fatalf("goto: %v", err)
	}
	tree, err := page.Snapshot(ctx, nil)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	text := tree.FormattedTree

	// Where and how big: a size and a position on every actionable line.
	if !strings.Contains(text, "×") || !strings.Contains(text, "@") {
		t.Errorf("no geometry in:\n%s", text)
	}
	// What is on top: the link sits under the fixed banner, and the tree says so.
	if !strings.Contains(text, "covered by") {
		t.Errorf("the covered link is not marked:\n%s", text)
	}
	// What state: a disabled button is not a button you can press.
	if !strings.Contains(text, "[disabled]") {
		t.Errorf("the disabled button is not marked:\n%s", text)
	}
	// What it holds: the value an agent would otherwise screenshot to read.
	if !strings.Contains(text, "= billing@acme.test") {
		t.Errorf("the input value is missing:\n%s", text)
	}
	if !strings.Contains(text, "[required]") {
		t.Errorf("the required input is not marked:\n%s", text)
	}
}

func TestSnapshotDoesNotRepeatFlags(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<label><input type="checkbox" checked> Save this card</label>`))
	}))
	defer host.Close()
	if _, err := page.Goto(ctx, host.URL, nil); err != nil {
		t.Fatalf("goto: %v", err)
	}
	tree, err := page.Snapshot(ctx, nil)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	for _, line := range strings.Split(tree.FormattedTree, "\n") {
		if strings.Count(line, "[checked]") > 1 {
			t.Fatalf("a line says [checked] twice:\n%s", line)
		}
		// A checkbox's value is always "on"; printing it is noise.
		if strings.Contains(line, "checkbox") && strings.Contains(line, "= on") {
			t.Fatalf("the checkbox prints its meaningless value:\n%s", line)
		}
	}
}
