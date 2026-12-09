package openwebhands

import "testing"

func TestExpandSubstitutes(t *testing.T) {
	got := expand("type %user% / %pass%", Variables{"user": "me", "pass": 1234})
	if got != "type me / 1234" {
		t.Fatalf("got %q", got)
	}
}

func TestExpandLeavesUnknownPlaceholders(t *testing.T) {
	if got := expand("type %nope%", Variables{"other": "x"}); got != "type %nope%" {
		t.Fatalf("got %q; want the placeholder untouched", got)
	}
}
