package mapper

import (
	"strings"
	"testing"

	"openwebhands/contracts"
)

// TestCompactAnswersWithTheDelta is the claim the product is sold on: a page that
// did not change costs one line, not a second copy of itself.
//
// It did not, for a while. Look computed the delta and wrote it into the full
// outline, and the default view — the one every caller gets — re-rendered every
// target anyway. The bug was invisible in the tests and obvious the first time
// the two servers were measured side by side.
func TestCompactAnswersWithTheDelta(t *testing.T) {
	el := contracts.Element{Handle: "[1]", Role: "button", Name: "Sign in"}
	view := contracts.PageView{
		URL: "https://example.com", Title: "Example",
		Targets:   []contracts.Element{el},
		Unchanged: 1,
		Delta:     &contracts.PageDelta{},
	}
	got := view.Compact()
	if !strings.Contains(got, "no change since the last look") {
		t.Fatalf("an unchanged page must say so in one line, got:\n%s", got)
	}
	if strings.Contains(got, "Sign in") {
		t.Fatalf("an unchanged page must not re-list its targets, got:\n%s", got)
	}
	if n := len(strings.Fields(got)); n > 20 {
		t.Fatalf("the no-change answer costs %d words; it should be a line", n)
	}
}

// TestCompactListsOnlyWhatChanged is the other half: when something did change,
// the caller gets the change and not the page.
func TestCompactListsOnlyWhatChanged(t *testing.T) {
	added := contracts.Element{Handle: "[2]", Role: "button", Name: "Continue"}
	view := contracts.PageView{
		URL: "https://example.com", Title: "Example",
		Targets:   []contracts.Element{added},
		Unchanged: 12,
		Delta:     &contracts.PageDelta{Added: []contracts.Element{added}},
	}
	got := view.Compact()
	if !strings.Contains(got, "Continue") {
		t.Fatalf("a change must be named, got:\n%s", got)
	}
	if !strings.Contains(got, "12 unchanged") {
		t.Fatalf("the count of unchanged controls must be stated, got:\n%s", got)
	}
}

// TestFirstLookIsFull guards the trap this hit in real use: navigation scans the
// page, and if that internal scan seeded the delta the caller's first look said
// "no change" about a page they had never seen.
func TestFirstLookIsFull(t *testing.T) {
	el := contracts.Element{Handle: "[1]", Role: "button", Name: "Sign in"}
	view := contracts.PageView{URL: "https://example.com", Title: "Example", Targets: []contracts.Element{el}}
	if got := view.Compact(); !strings.Contains(got, "Sign in") {
		t.Fatalf("a first look (no delta) must describe the page, got:\n%s", got)
	}
}
