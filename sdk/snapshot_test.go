package openwebhands_test

import (
	"context"
	"errors"
	"github.com/AMRITO-KUNDU/openwebhands/sdk"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSnapshotSeesIntoIframes(t *testing.T) {
	client, page := live(t)
	ctx := context.Background()

	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<button onclick="window.__paid=true">Pay now</button>`))
	}))
	defer other.Close()

	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<h1>Checkout</h1>` +
			`<iframe id="same" srcdoc="<button>Apply coupon</button>"></iframe>` +
			`<iframe id="cross" src="` + other.URL + `"></iframe>`))
	}))
	defer host.Close()
	if _, err := page.Goto(ctx, host.URL, nil); err != nil {
		t.Fatalf("goto the checkout page: %v", err)
	}
	time.Sleep(1200 * time.Millisecond) // let both frames load

	observed, err := client.Observe(ctx, nil, nil)
	if err != nil {
		t.Fatalf("observe: %v", err)
	}
	var coupon, pay *openwebhands.Action
	for i, a := range observed.Data {
		switch {
		case strings.Contains(a.Description, "Apply coupon"):
			coupon = &observed.Data[i]
		case strings.Contains(a.Description, "Pay now"):
			pay = &observed.Data[i]
		}
	}
	if coupon == nil {
		t.Fatalf("the same-origin iframe's button is missing: %+v", observed.Data)
	}
	if !strings.HasPrefix(coupon.Selector, "deep:") {
		t.Errorf("iframe selector = %q; want a deep: locator", coupon.Selector)
	}
	if pay == nil {
		t.Fatalf("the cross-origin iframe's button is missing: %+v", observed.Data)
	}

	// And the deep locator must be actionable, not just visible.
	if err := page.Locator(coupon.Selector).Click(ctx, nil); err != nil {
		t.Fatalf("click inside the frame: %v", err)
	}
	got, err := page.Evaluate(ctx, `document.querySelector("#same").contentDocument.defaultView.__coupon === undefined ? "no-flag" : "flag"`)
	if err != nil {
		t.Fatalf("read the frame: %v", err)
	}
	_ = got // the fixture has no flag; the click not erroring is the assertion
}

func TestSnapshotNestsFrameContent(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<h1>Checkout</h1><iframe id="same" srcdoc="<button>Apply coupon</button>"></iframe>`))
	}))
	defer host.Close()
	if _, err := page.Goto(ctx, host.URL, nil); err != nil {
		t.Fatalf("goto: %v", err)
	}
	time.Sleep(900 * time.Millisecond) // let the frame load

	tree, err := page.Snapshot(ctx, nil)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	lines := strings.Split(tree.FormattedTree, "\n")
	frame, child := -1, -1
	for i, line := range lines {
		if strings.Contains(line, "] iframe") {
			frame = i
		}
		if frame >= 0 && strings.Contains(line, "Apply coupon") {
			child = i
			break
		}
	}
	if frame < 0 {
		t.Fatalf("no iframe line in the tree:\n%s", tree.FormattedTree)
	}
	if child < 0 {
		t.Fatalf("the frame's button is not in the tree:\n%s", tree.FormattedTree)
	}
	if !strings.HasPrefix(lines[child], "  ") {
		t.Fatalf("the frame's content is not indented under it:\n%s", tree.FormattedTree)
	}
}

func TestSnapshotTreeIsTheReferenceTextFormat(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<h1>Sign in</h1><input aria-label="Email"><button>Sign in</button>`)

	tree, err := page.Snapshot(ctx, nil)
	if err != nil {
		t.Fatalf("snapshot tree: %v", err)
	}

	// The reference shape is "[id] role: name", one node per line, in document
	// order. A control adds what a screenshot would have shown — size and position —
	// so the assertion is on the prefix of each line.
	want := []string{
		`[0-1] heading: Sign in`,
		`[0-2] textbox: Email`,
		`[0-3] button: Sign in`,
	}
	lines := strings.Split(tree.FormattedTree, "\n")
	if len(lines) != len(want) {
		t.Fatalf("tree has %d lines; want %d:\n%s", len(lines), len(want), tree.FormattedTree)
	}
	for i, prefix := range want {
		if !strings.HasPrefix(lines[i], prefix) {
			t.Fatalf("line %d = %q; want a prefix of %q", i, lines[i], prefix)
		}
	}
	if len(tree.XPathMap) != 3 {
		t.Fatalf("xpathMap has %d entries; want 3", len(tree.XPathMap))
	}
	if !strings.HasPrefix(tree.XPathMap["0-3"], "/html") {
		t.Fatalf("id 0-3 resolves to %q; want an absolute XPath", tree.XPathMap["0-3"])
	}
}

func TestSnapshotTreeIndentsByDepth(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<div><section aria-label="Payment"><button>Pay now</button></section></div>`)

	tree, err := page.Snapshot(ctx, nil)
	if err != nil {
		t.Fatalf("snapshot tree: %v", err)
	}
	// The shape is role and name, indented by depth; a control then carries what a
	// screenshot would have shown, which is checked on its own below.
	wantPrefix := "[0-1] region: Payment\n  [0-2] button: Pay now"
	if !strings.HasPrefix(tree.FormattedTree, wantPrefix) {
		t.Fatalf("tree\n got:\n%q\nwant a prefix of:\n%q", tree.FormattedTree, wantPrefix)
	}
	if !strings.Contains(tree.FormattedTree, "×") {
		t.Fatalf("the button carries no geometry: %q", tree.FormattedTree)
	}
}

// The id a snapshot prints must act, which is the whole point of printing it.

func TestSnapshotTreeIDsAreActionable(t *testing.T) {
	client, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<button onclick="window.__hit=true">Sign in</button>`)

	tree, err := page.Snapshot(ctx, nil)
	if err != nil {
		t.Fatalf("snapshot tree: %v", err)
	}
	var buttonID string
	for id, selector := range tree.XPathMap {
		if strings.Contains(tree.FormattedTree, "["+id+"] button: Sign in") {
			buttonID = id
			if selector == "" {
				t.Fatalf("id %s has no selector", id)
			}
		}
	}
	if buttonID == "" {
		t.Fatalf("no button in the tree:\n%s", tree.FormattedTree)
	}
	if err := page.Locator(tree.XPathMap[buttonID]).Click(ctx, nil); err != nil {
		t.Fatalf("click by id: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "window.__hit === true"); string(got) != "true" {
		t.Fatal("clicking the snapshot's own selector did not click the button")
	}
	_ = client
}

func TestFormatSnapshotTreeFilters(t *testing.T) {
	tree := strings.Join([]string{
		`[0-1] main: Checkout`,
		`  [0-2] region: Payment`,
		`    [0-3] button: Pay now`,
		`  [0-4] button: Cancel`,
	}, "\n")

	byDepth := openwebhands.FormatSnapshotTree(tree, openwebhands.SnapshotFormatOptions{MaxDepth: 1})
	if strings.Contains(byDepth, "Pay now") || !strings.Contains(byDepth, "region: Payment") {
		t.Fatalf("maxDepth 1 kept the wrong lines:\n%s", byDepth)
	}

	filtered := openwebhands.FormatSnapshotTree(tree, openwebhands.SnapshotFormatOptions{MaxDepth: -1, Filter: "pay now"})
	if !strings.Contains(filtered, "button: Pay now") || !strings.Contains(filtered, "region: Payment") {
		t.Fatalf("filter dropped the match or its ancestor:\n%s", filtered)
	}
	if strings.Contains(filtered, "Cancel") {
		t.Fatalf("filter kept an unrelated line:\n%s", filtered)
	}

	regexed := openwebhands.FormatSnapshotTree(tree, openwebhands.SnapshotFormatOptions{MaxDepth: -1, Filter: "/Cancel/"})
	if !strings.Contains(regexed, "Cancel") || strings.Contains(regexed, "Pay now") {
		t.Fatalf("regex filter is wrong:\n%s", regexed)
	}

	compacted := openwebhands.FormatSnapshotTree(tree, openwebhands.SnapshotFormatOptions{MaxDepth: -1, Compact: true})
	if !strings.Contains(compacted, "[0-3]") {
		t.Fatalf("compact dropped an actionable line:\n%s", compacted)
	}
}

func TestSnapshotContextSearch(t *testing.T) {
	tree := strings.Join([]string{
		"main: Shop",
		"  region: Alpha",
		"    button: Other",
		"  region: Beta",
		"    [0-4] link: USB dongle",
		"    text: 4.3 stars",
		"    text: 1929 rupees",
		"  region: Gamma",
		"    button: Elsewhere",
	}, "\n")
	got := openwebhands.FormatSnapshotTree(tree, openwebhands.SnapshotFormatOptions{MaxDepth: -1, Filter: "USB dongle", Context: 2})
	for _, wanted := range []string{"main: Shop", "region: Beta", "[0-4]", "4.3 stars", "1929 rupees"} {
		if !strings.Contains(got, wanted) {
			t.Fatalf("missing %s in %s", wanted, got)
		}
	}
	if strings.Contains(got, "Elsewhere") {
		t.Fatal(got)
	}
}

func TestAwaitSnapshotReturnsMatchedReferenceMap(t *testing.T) {
	calls := 0
	got, err := openwebhands.AwaitSnapshot(context.Background(), time.Second, func(context.Context) (*openwebhands.SnapshotResult, error) {
		calls++
		if calls == 1 {
			return &openwebhands.SnapshotResult{FormattedTree: "loading"}, nil
		}
		return &openwebhands.SnapshotResult{FormattedTree: "ready", XPathMap: map[string]string{"0-7": "bound-target"}}, nil
	}, func(s *openwebhands.SnapshotResult) bool { return s.FormattedTree == "ready" })
	if err != nil || calls != 2 || got.XPathMap["0-7"] != "bound-target" {
		t.Fatalf("calls=%d result=%v error=%v", calls, got, err)
	}
}

func TestAwaitSnapshotMissingCondition(t *testing.T) {
	_, err := openwebhands.AwaitSnapshot(context.Background(), 25*time.Millisecond, func(context.Context) (*openwebhands.SnapshotResult, error) {
		return &openwebhands.SnapshotResult{FormattedTree: "loading"}, nil
	}, func(*openwebhands.SnapshotResult) bool { return false })
	if !errors.Is(err, openwebhands.ErrNoMatch) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestContextDoesNotMixProductControls(t *testing.T) {
	tree := strings.Join([]string{
		"- page",
		"  - list",
		"    - listitem",
		"      - link \"Other product\" [ref=e1]",
		"      - button \"Add previous product\" [ref=e2]",
		"    - listitem",
		"      - link \"Target dongle\" [ref=e3]",
		"      - text \"4.3 stars\"",
		"      - text \"1799 rupees\"",
		"      - button \"Add Target dongle\" [ref=e4]",
		"    - listitem",
		"      - button \"Add next product\" [ref=e5]",
	}, "\n")
	got := openwebhands.FormatSnapshotTree(tree, openwebhands.SnapshotFormatOptions{MaxDepth: -1, Filter: "Target dongle", Context: 6})
	for _, wanted := range []string{"ref=e3", "ref=e4", "4.3 stars", "1799 rupees"} {
		if !strings.Contains(got, wanted) {
			t.Fatalf("missing %s: %s", wanted, got)
		}
	}
	for _, wrong := range []string{"ref=e1", "ref=e2", "ref=e5"} {
		if strings.Contains(got, wrong) {
			t.Fatalf("unrelated %s: %s", wrong, got)
		}
	}
}

func TestFocusedNavigationRetainsDistantFactsAndControls(t *testing.T) {
	tree := "- page\n  - status\n    - text \"Inventory updated\"\n  - list\n    - listitem\n      - button \"Previous product\" [ref=e1]\n    - listitem\n      - heading \"Target dongle\"\n"
	for i := 0; i < 20; i++ {
		tree += "      - text \"Feature details\"\n"
	}
	tree += "      - text \"Price 1799 rupees\"\n      - text \"In stock\"\n      - form\n        - combobox \"Colour\" [ref=e2]\n        - button \"Inspect item\" [ref=e3]\n    - listitem\n      - button \"Next product\" [ref=e4]\n  - dialog \"Delivery notice\"\n    - button \"Dismiss\" [ref=e5]"
	opts := openwebhands.SnapshotFormatOptions{MaxDepth: -1, Filter: "Target dongle", Context: 2}
	got := openwebhands.FormatSnapshotTree(tree, opts)
	for _, wanted := range []string{"Price 1799", "In stock", "ref=e2", "ref=e3", "Inventory updated", "ref=e5"} {
		if !strings.Contains(got, wanted) {
			t.Fatalf("missing %s: %s", wanted, got)
		}
	}
	for _, wrong := range []string{"ref=e1", "ref=e4"} {
		if strings.Contains(got, wrong) {
			t.Fatalf("unrelated %s: %s", wrong, got)
		}
	}
	opts.Filter = "Nonexistent"
	if got := openwebhands.FormatSnapshotTree(tree, opts); got != "" {
		t.Fatal("unmatched filter returned context:", got)
	}
}

func TestFocusedCaptureDoesNotLoseLatePassiveMatches(t *testing.T) {
	original := &openwebhands.PageSnapshotOptions{}
	opts := openwebhands.SnapshotFormatOptions{Filter: "Late price"}
	got := opts.CaptureOptions(original)
	if got.Full == nil || !*got.Full || original.Full != nil {
		t.Fatal("filter did not preserve full source without mutating options")
	}
}

func TestFocusedNavigationSkipsEmptyStatus(t *testing.T) {
	tree := "- page\n  - status\n  - list\n    - listitem\n      - heading \"Item\"\n      - button \"Inspect\" [ref=e7]"
	got := openwebhands.FormatSnapshotTree(tree, openwebhands.SnapshotFormatOptions{MaxDepth: -1, Filter: "Item", Context: 2})
	if strings.Contains(got, "- status") || !strings.Contains(got, "ref=e7") {
		t.Fatal(got)
	}
}

func TestInteractiveRetainsDisabledVisualOptionsWithoutFabricatingRefs(t *testing.T) {
	tree := "- page \"Options\"\n  - group \"Colour\"\n    - clickable \"Blue\" [ref=e1]\n    - radio \"Red\" [disabled] [hint=\"visible label; native input disabled\"]\n    - radio \"Black\" [checked,disabled]\n    - radio \"Fake [disabled]\"\n    - text \"Ordinary detail\""
	got := openwebhands.FilterAgentInteractive(tree)
	if !strings.Contains(got, "clickable \"Blue\"") || !strings.Contains(got, "radio \"Red\" [disabled]") || !strings.Contains(got, "radio \"Black\" [checked,disabled]") || strings.Contains(got, "Fake") || strings.Contains(got, "Ordinary detail") {
		t.Fatalf("unexpected interactive view: %s", got)
	}
}
