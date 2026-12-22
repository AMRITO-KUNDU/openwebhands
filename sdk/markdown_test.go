package openwebhands_test

import (
	"strings"
	"testing"

	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

// The markdown is the page as a document: headings, a nav line, a list of rows,
// and every control still carrying the id that acts on it.

const sampleTree = `[0-1] banner
  [0-2] navigation
    [0-3] link: Home
    [0-4] link: Invoices
[0-8] main: Invoices
  [0-9] heading: Invoices
  [0-10] text: Showing 3 of 3 invoices for Acme Corp.
  [0-11] table: Recent invoices
    [0-12] row: INV-001 · 1 Nov 2026 · ₹12,000 · Paid
      [0-13] button: View
    [0-15] row: INV-002 · 1 Dec 2026 · ₹8,500 · Unpaid
      [0-16] button: Pay now
  [0-19] form
    [0-20] textbox: Billing email
    [0-22] checkbox: Save this card
    [0-25] button: Save changes
    [0-26] button: Cancel`

func TestMarkdownReadsLikeThePage(t *testing.T) {
	got := openwebhands.Markdown(sampleTree)

	// The heading becomes a heading, at the depth the tree put it.
	if !strings.Contains(got, "## Invoices") {
		t.Errorf("no heading in:\n%s", got)
	}
	// Sibling links share one nav line.
	if !strings.Contains(got, "[Home](id:0-3) · [Invoices](id:0-4)") {
		t.Errorf("the nav is not one line:\n%s", got)
	}
	// A row and its button are one line, so the two "Pay now"s are tellable.
	if !strings.Contains(got, "- INV-002 · 1 Dec 2026 · ₹8,500 · Unpaid — [Pay now](id:0-16)") {
		t.Errorf("the row and its button are not one line:\n%s", got)
	}
	// Prose survives as prose.
	if !strings.Contains(got, "Showing 3 of 3 invoices for Acme Corp.") {
		t.Errorf("the paragraph is missing:\n%s", got)
	}
	// The landmark whose name repeats the heading is not printed twice.
	if strings.Count(got, "Invoices") > 3 {
		t.Errorf("a repeated landmark name is still there:\n%s", got)
	}
}

func TestMarkdownKeepsEveryActionableID(t *testing.T) {
	got := openwebhands.Markdown(sampleTree)
	for _, id := range []string{"0-3", "0-4", "0-13", "0-16", "0-25", "0-26"} {
		if !strings.Contains(got, "(id:"+id+")") {
			t.Errorf("id %s is not in the markdown:\n%s", id, got)
		}
	}
	// Options belong to their select and are not lines of their own.
	if strings.Contains(got, "option") {
		t.Errorf("an option leaked into the document:\n%s", got)
	}
}

func TestMarkdownIsSmallerThanTheTree(t *testing.T) {
	got := openwebhands.Markdown(sampleTree)
	if len(got) >= len(sampleTree) {
		t.Fatalf("markdown %d chars is not shorter than the tree %d", len(got), len(sampleTree))
	}
}

func TestMarkdownWithIDsAppendsTheMap(t *testing.T) {
	got := openwebhands.MarkdownWithIDs(sampleTree, map[string]string{
		"0-13": "/html[1]/body[1]/main[1]/table[1]/tbody[1]/tr[1]/td[5]/button[1]",
		"0-9":  "/html[1]/body[1]/main[1]/h1[1]",
	})
	if !strings.Contains(got, "---") {
		t.Fatalf("no separator before the map:\n%s", got)
	}
	// 0-9 before 0-13: a string sort would put 0-13 first.
	if strings.Index(got, "`0-9`") > strings.Index(got, "`0-13`") {
		t.Fatalf("the map is not in numeric order:\n%s", got)
	}
}
