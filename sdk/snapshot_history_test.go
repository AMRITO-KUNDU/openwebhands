package openwebhands

import (
	"strings"
	"testing"
)

func TestSnapshotHistorySharedDiff(t *testing.T) {
	var h SnapshotHistory
	before := "- page\n  - article\n    - button \"Add\" [ref=e9]\n    - status\n      - text \"Cart empty\"\n  - footer"
	after := strings.Replace(before, "Cart empty", "Beta added", 1)
	first := h.Delta("tab-1|agent", before, "https://example.test", false)
	if first["kind"] != "full" {
		t.Fatal(first)
	}
	next := h.Delta("tab-1|agent", after, "https://example.test", false)
	if next["kind"] != "delta" || !strings.Contains(FormatSnapshotChange(next), "Beta added") {
		t.Fatal(next)
	}
	if h.Delta("tab-1|agent", after, "https://example.test", false)["kind"] != "unchanged" {
		t.Fatal("expected unchanged")
	}
	h.ResetPrefix("tab-1|")
	if h.Delta("tab-1|agent", after, "https://example.test", false)["kind"] != "full" {
		t.Fatal("expected full after reset")
	}
}
