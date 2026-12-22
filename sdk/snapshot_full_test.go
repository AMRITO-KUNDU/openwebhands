package openwebhands_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

// "Nothing cut" has to mean nothing: no element cap, no tree cap, no name sliced.

func TestSnapshotFullKeepsEveryRow(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	// 400 rows is 800 nodes — past both the 400-element and 600-node caps.
	var rows strings.Builder
	for i := 0; i < 400; i++ {
		fmt.Fprintf(&rows, "<tr><td>Item %d</td><td>%d</td><td><button>Buy</button></td></tr>", i, i*7)
	}
	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, "<h1>Orders</h1><table><caption>Orders</caption>%s</table>", rows.String())
	}))
	defer host.Close()
	if _, err := page.Goto(ctx, host.URL, nil); err != nil {
		t.Fatalf("goto: %v", err)
	}

	capped, err := page.Snapshot(ctx, nil)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	full := true
	everything, err := page.Snapshot(ctx, &openwebhands.PageSnapshotOptions{Full: &full})
	if err != nil {
		t.Fatalf("full snapshot: %v", err)
	}

	cappedLines := strings.Count(capped.FormattedTree, "\n") + 1
	fullLines := strings.Count(everything.FormattedTree, "\n") + 1
	if fullLines <= cappedLines {
		t.Fatalf("full kept %d lines and the capped snapshot %d; full should keep more", fullLines, cappedLines)
	}
	// Every row is there, including the last one, which a cap would have dropped.
	if !strings.Contains(everything.FormattedTree, "Item 399") {
		t.Fatalf("the last row is missing from the full snapshot:\n%s",
			tail(everything.FormattedTree, 400))
	}
	if strings.Contains(capped.FormattedTree, "Item 399") {
		t.Errorf("the capped snapshot kept the last row; the cap is not biting, so this test proves nothing")
	}
}

// tail is the last n characters, for a failure message that stays readable.
func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return "…" + s[len(s)-n:]
}

func TestCLITreeDrawsBranches(t *testing.T) {
	tree := `[0-1] banner
  [0-2] navigation
    [0-3] link: Home
[0-5] main: Invoices
  [0-6] heading: Invoices`
	got := openwebhands.CLITree(tree)

	for _, want := range []string{
		"├─ [0-1] banner",
		"│  └─ [0-2] navigation",
		"│     └─ [0-3] link: Home",
		"└─ [0-5] main: Invoices",
		"   └─ [0-6] heading: Invoices",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	// An id is still an id: the drawing is not decoration.
	if !strings.Contains(got, "[0-3]") {
		t.Errorf("ids were dropped:\n%s", got)
	}
}
