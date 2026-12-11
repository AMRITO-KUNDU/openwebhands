package openwebhands_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A tree that lists three identical "Pay now" buttons and no amounts is not a
// description of a page — it is a list of controls with the page removed. These
// tests hold the two things that make the tree readable: rows carry their cells,
// and prose appears as text.

func TestSnapshotShowsRowTextSoButtonsAreTellable(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<h1>Invoices</h1>
			<p>Showing 2 invoices for Acme Corp.</p>
			<table><caption>Recent invoices</caption><tbody>
			  <tr><td>INV-001</td><td>₹12,000</td><td>Paid</td><td><button>View</button></td></tr>
			  <tr><td>INV-002</td><td>₹8,500</td><td>Unpaid</td><td><button>Pay now</button></td></tr>
			</tbody></table>`))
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

	// The row says what it is, so the two "Pay now" buttons are distinguishable.
	if !strings.Contains(text, "row: INV-002 · ₹8,500 · Unpaid") {
		t.Fatalf("the row does not carry its cells:\n%s", text)
	}
	// Prose survives: the sentence above the table is part of what the page says.
	if !strings.Contains(text, "text: Showing 2 invoices for Acme Corp.") {
		t.Fatalf("the paragraph is missing from the tree:\n%s", text)
	}
	// The button sits under its row, not floating at the table's edge.
	lines := strings.Split(text, "\n")
	row, button := -1, -1
	for i, line := range lines {
		if strings.Contains(line, "row: INV-002") {
			row = i
		}
		if row >= 0 && strings.Contains(line, "button: Pay now") {
			button = i
			break
		}
	}
	if row < 0 || button < 0 || button != row+1 {
		t.Fatalf("the button is not nested under its row:\n%s", text)
	}
	if !strings.HasPrefix(lines[button], "    ") {
		t.Fatalf("the button is not indented under the row:\n%s", text)
	}
}

func TestSnapshotKeepsEmptyRowsOut(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<ul><li>First</li><li></li><li>Third</li></ul>`))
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
		trimmed := strings.TrimSpace(line)
		if strings.HasSuffix(trimmed, "listitem") || strings.HasSuffix(trimmed, "listitem:") {
			t.Fatalf("a list item with no text was emitted:\n%s", tree.FormattedTree)
		}
	}
	if !strings.Contains(tree.FormattedTree, "listitem: Third") {
		t.Fatalf("the list items that do have text are missing:\n%s", tree.FormattedTree)
	}
}
