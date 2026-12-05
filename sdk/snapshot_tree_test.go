package stagehand_test

import (
	"context"
	"strings"
	"testing"

	stagehand "openwebhands/sdk"
)

// The snapshot text is the output an agent reads, so it is asserted as text:
// same lines, same indentation, same bracketed ids, same "role: name".
func TestSnapshotTreeIsStagehandsTextFormat(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<h1>Sign in</h1><input aria-label="Email"><button>Sign in</button>`)

	tree, err := page.SnapshotTree(ctx, nil)
	if err != nil {
		t.Fatalf("snapshot tree: %v", err)
	}

	want := strings.Join([]string{
		`[0-1] heading: Sign in`,
		`[0-2] textbox: Email`,
		`[0-3] button: Sign in`,
	}, "\n")
	if tree.FormattedTree != want {
		t.Fatalf("tree\n got:\n%s\nwant:\n%s", tree.FormattedTree, want)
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

	tree, err := page.SnapshotTree(ctx, nil)
	if err != nil {
		t.Fatalf("snapshot tree: %v", err)
	}
	want := "[0-1] region: Payment\n  [0-2] button: Pay now"
	if tree.FormattedTree != want {
		t.Fatalf("tree\n got:\n%q\nwant:\n%q", tree.FormattedTree, want)
	}
}

// The id a snapshot prints must act, which is the whole point of printing it.
func TestSnapshotTreeIDsAreActionable(t *testing.T) {
	client, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<button onclick="window.__hit=true">Sign in</button>`)

	tree, err := page.SnapshotTree(ctx, nil)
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

	byDepth := stagehand.FormatSnapshotTree(tree, stagehand.SnapshotFormatOptions{MaxDepth: 1})
	if strings.Contains(byDepth, "Pay now") || !strings.Contains(byDepth, "region: Payment") {
		t.Fatalf("maxDepth 1 kept the wrong lines:\n%s", byDepth)
	}

	filtered := stagehand.FormatSnapshotTree(tree, stagehand.SnapshotFormatOptions{MaxDepth: -1, Filter: "pay now"})
	if !strings.Contains(filtered, "button: Pay now") || !strings.Contains(filtered, "region: Payment") {
		t.Fatalf("filter dropped the match or its ancestor:\n%s", filtered)
	}
	if strings.Contains(filtered, "Cancel") {
		t.Fatalf("filter kept an unrelated line:\n%s", filtered)
	}

	regexed := stagehand.FormatSnapshotTree(tree, stagehand.SnapshotFormatOptions{MaxDepth: -1, Filter: "/Cancel/"})
	if !strings.Contains(regexed, "Cancel") || strings.Contains(regexed, "Pay now") {
		t.Fatalf("regex filter is wrong:\n%s", regexed)
	}

	compacted := stagehand.FormatSnapshotTree(tree, stagehand.SnapshotFormatOptions{MaxDepth: -1, Compact: true})
	if !strings.Contains(compacted, "[0-3]") {
		t.Fatalf("compact dropped an actionable line:\n%s", compacted)
	}
}
