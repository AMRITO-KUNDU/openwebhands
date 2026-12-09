package openwebhands_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"openwebhands/sdk"
)

// Narrowing a locator, and the two things a person can do that a pointer cannot:
// read the state a control reports, and fire the click a page listens for.

func TestChainedLocatorNarrowsToTheRightCard(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<div class="card">Billing <button onclick="window.__hit='billing'">Pay</button></div>`+
		`<div class="card">Shipping <button onclick="window.__hit='shipping'">Pay</button></div>`)

	err := page.Locator(".card").Filter(&openwebhands.LocatorFilterOptions{HasText: "Billing"}).
		Locator("button").Click(ctx, nil)
	if err != nil {
		t.Fatalf("chained click: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "window.__hit || ''"); !strings.Contains(string(got), "billing") {
		t.Fatalf("clicked %s; want the Billing card's button", got)
	}
}

func TestFilterHasNotTextAndNth(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<div class="card">Billing</div><div class="card">Billing archived</div>`+
		`<button onclick="window.__hit='first'">Go</button><button onclick="window.__hit='second'">Go</button>`)

	kept, err := page.Locator(".card").Filter(&openwebhands.LocatorFilterOptions{HasText: "Billing", HasNotText: "archived"}).Count(ctx)
	if err != nil || kept != 1 {
		t.Fatalf("filter kept %d cards, err=%v; want 1", kept, err)
	}

	if err := page.Locator("button").Nth(1).Click(ctx, nil); err != nil {
		t.Fatalf("nth click: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "window.__hit || ''"); !strings.Contains(string(got), "second") {
		t.Fatalf("nth(1) clicked %s; want the second button", got)
	}

	if err := page.Locator("button").First().Click(ctx, nil); err != nil {
		t.Fatalf("first click: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "window.__hit || ''"); !strings.Contains(string(got), "first") {
		t.Fatalf("first() clicked %s; want the first button", got)
	}
}

func TestSendClickEventFiresWithoutAPointer(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	// The button is behind an overlay: a real pointer click would hit the overlay,
	// and a DOM click event still reaches the button.
	setPage(t, page, `<button id="behind" onclick="window.__fired=true">Save</button>`+
		`<div style="position:fixed;inset:0;background:rgba(0,0,0,0.1)"></div>`)

	if err := page.Locator("#behind").SendClickEvent(ctx, nil); err != nil {
		t.Fatalf("send click event: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "window.__fired === true"); string(got) != "true" {
		t.Fatal("the DOM click event did not reach the handler")
	}
}

func TestGetByRoleStateFilters(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<label><input type="checkbox" id="agree"> I agree</label><h2>Terms</h2>`)

	// Absent checked state does not match true, so this must fail before the tick.
	before := page.GetByRole("checkbox", &openwebhands.GetByRoleOptions{Name: "I agree", Checked: ptr(true)})
	if err := before.Click(ctx, nil); err == nil {
		t.Fatal("an unchecked box matched Checked=true")
	}

	if err := page.Locator("#agree").Check(ctx, nil); err != nil {
		t.Fatalf("check: %v", err)
	}
	after := page.GetByRole("checkbox", &openwebhands.GetByRoleOptions{Name: "I agree", Checked: ptr(true)})
	if err := after.Click(ctx, nil); err != nil {
		t.Fatalf("checked filter did not match a checked box: %v", err)
	}

	level := page.GetByRole("heading", &openwebhands.GetByRoleOptions{Name: "Terms", Level: ptr(2)})
	if err := level.Highlight(ctx); err != nil {
		t.Fatalf("level filter did not match the h2: %v", err)
	}
	wrongLevel := page.GetByRole("heading", &openwebhands.GetByRoleOptions{Name: "Terms", Level: ptr(3)})
	if err := wrongLevel.Highlight(ctx); err == nil {
		t.Fatal("level 3 matched an h2")
	}
}

func TestToolsOnAPageWithoutWebMCP(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<p>no tools here</p>`)

	tools, err := page.Tools(ctx)
	if err != nil {
		t.Fatalf("tools: %v", err)
	}
	if len(tools) != 0 {
		t.Fatalf("tools = %+v; want none on a page that registers nothing", tools)
	}
}

func TestExperimentalBatchRunsTheCallback(t *testing.T) {
	client, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<h1>Batch</h1><button onclick="window.__batched=true">Go</button>`)

	out, err := client.ExperimentalBatch(ctx, map[string]any{"label": "Go"}, func(ctx context.Context, batch *openwebhands.BatchContext) (any, error) {
		heading, err := batch.Page.Locator("h1").Text(ctx)
		if err != nil {
			return nil, err
		}
		if err := batch.Page.GetByText("Go", nil).Click(ctx, nil); err != nil {
			return nil, err
		}
		return map[string]any{
			"heading": heading,
			"input":   batch.Input,
			"clicked": true,
		}, nil
	})
	if err != nil {
		t.Fatalf("batch: %v", err)
	}
	result, ok := out.(map[string]any)
	if !ok || result["heading"] != "Batch" || result["clicked"] != true {
		t.Fatalf("batch result = %+v", out)
	}
	if got, _ := page.Evaluate(ctx, "window.__batched === true"); string(got) != "true" {
		t.Fatal("the callback's click did not land")
	}
}

func TestOnToolsAddedStopsAfterUnsubscribe(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<p>quiet</p>`)

	sub, err := page.OnToolsAdded(ctx, func(tools []openwebhands.WebMCPTool) {})
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	sub.Unsubscribe()
	sub.Unsubscribe() // idempotent: a second call must not panic
	time.Sleep(50 * time.Millisecond)
}
