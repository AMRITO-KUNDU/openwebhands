package openwebhands_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"openwebhands/sdk"
)

// The locators a person would use, and the live feed of the page.
//
// "Click Sign in" is how a human describes a target, so these are the tests that
// say whether an agent can be told what to do in the words a human would use.

func TestGetByTextClicksTheSmallestMatch(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<div id="wrap"><button onclick="window.__hit='button'">Sign in</button></div>`)

	if err := page.GetByText("Sign in", nil).Click(ctx, nil); err != nil {
		t.Fatalf("click by text: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "window.__hit || ''"); !strings.Contains(string(got), "button") {
		t.Fatalf("the click did not land on the button: %s", got)
	}
}

func TestGetByTextExactDoesNotMatchAPartial(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<button onclick="window.__hit=true">Sign in now</button>`)

	if err := page.GetByText("Sign in", &openwebhands.GetByTextOptions{Exact: true}).Click(ctx, nil); err == nil {
		t.Fatal("an exact match found a partial one")
	}
	if err := page.GetByText("Sign in now", &openwebhands.GetByTextOptions{Exact: true}).Click(ctx, nil); err != nil {
		t.Fatalf("exact match failed on the whole text: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "window.__hit === true"); string(got) != "true" {
		t.Fatal("the exact match did not click")
	}
}

func TestGetByRoleUsesTheAccessibleName(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	// The name comes from the label, not from the element's own text: this is the
	// computation a screen reader does and a CSS selector cannot.
	setPage(t, page, `<label for="go">Pay invoice</label><button id="go" onclick="window.__paid=true"></button>`)

	if err := page.GetByRole("button", &openwebhands.GetByRoleOptions{Name: "Pay invoice"}).Click(ctx, nil); err != nil {
		t.Fatalf("click by role: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "window.__paid === true"); string(got) != "true" {
		t.Fatal("the labelled button was not clicked")
	}
}

func TestGetByRoleReportsWhatItCouldNotFind(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<button>Sign in</button>`)

	err := page.GetByRole("button", &openwebhands.GetByRoleOptions{Name: "Refund"}).Click(ctx, nil)
	if err == nil {
		t.Fatal("a role that is not on the page resolved anyway")
	}
	if !strings.Contains(err.Error(), "Refund") {
		t.Fatalf("the error does not name what was missing: %v", err)
	}
}

func TestOnConsoleDeliversMessages(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<p>ready</p>`)

	events := make(chan openwebhands.ConsoleEvent, 8)
	sub, err := page.OnConsole(ctx, func(e openwebhands.ConsoleEvent) {
		select {
		case events <- e:
		default:
		}
	})
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	defer sub.Unsubscribe()

	if _, err := page.Evaluate(ctx, `(() => { console.log("ready to go"); return "ok"; })()`); err != nil {
		t.Fatalf("log: %v", err)
	}

	select {
	case e := <-events:
		if !strings.Contains(e.Text, "ready to go") {
			t.Fatalf("console event = %+v; want the message text", e)
		}
		if e.Level == "" {
			t.Fatalf("console event has no level: %+v", e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no console event arrived")
	}

	sub.Unsubscribe()
	if _, err := page.Evaluate(ctx, `(() => { console.log("after"); return "ok"; })()`); err != nil {
		t.Fatalf("log after unsubscribe: %v", err)
	}
	select {
	case e := <-events:
		t.Fatalf("an event arrived after unsubscribe: %+v", e)
	case <-time.After(300 * time.Millisecond):
	}
}

func TestOnResponseDeliversResponsesWithBodies(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Order", "A-1")
		_, _ = w.Write([]byte(`{"order":"A-1"}`))
	}))
	defer server.Close()

	type seen struct {
		status int
		header string
		body   string
	}
	found := make(chan seen, 8)
	sub, err := page.OnResponse(ctx, func(r *openwebhands.Response) {
		if !strings.Contains(r.URL(), "/api/orders") {
			return
		}
		body, _ := r.Text(context.Background())
		select {
		case found <- seen{status: r.Status(), header: r.Headers()["X-Order"], body: body}:
		default:
		}
	})
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	defer sub.Unsubscribe()

	if _, err := page.Goto(ctx, server.URL+"/api/orders", nil); err != nil {
		t.Fatalf("goto: %v", err)
	}

	select {
	case got := <-found:
		if got.status != 200 {
			t.Fatalf("status = %d; want 200", got.status)
		}
		if got.header != "A-1" {
			t.Fatalf("X-Order = %q", got.header)
		}
		if !strings.Contains(got.body, `"order":"A-1"`) {
			t.Fatalf("body = %q", got.body)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("no response event arrived")
	}
}

func TestOnRejectsUnknownEvents(t *testing.T) {
	_, page := live(t)
	if _, err := page.On(context.Background(), "dialog", func(openwebhands.ConsoleEvent) {}); err == nil {
		t.Fatal("an unsupported event name was accepted")
	}
}
