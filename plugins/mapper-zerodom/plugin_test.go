package mapper

import (
	"testing"

	"openwebhands/contracts"
)

// TestRefStableAndPageScoped locks in the ref model: refs are stable within a
// page and reset when the URL changes, so a recipe's refs are deterministic.
func TestRefStableAndPageScoped(t *testing.T) {
	m := NewZeroDOMMapper("")
	m.syncPage("https://a")

	if got := m.refFor("username"); got != "1" {
		t.Fatalf("first ref = %q, want 1", got)
	}
	if got := m.refFor("password"); got != "2" {
		t.Fatalf("second ref = %q, want 2", got)
	}
	// Same page: refs persist.
	m.syncPage("https://a")
	if got := m.refFor("username"); got != "1" {
		t.Fatalf("ref after same-URL sync = %q, want 1 (stable)", got)
	}
	// New page: refs reset and restart at 1.
	m.syncPage("https://b")
	if got := m.refFor("username"); got != "1" {
		t.Fatalf("ref after new-URL sync = %q, want 1 (reset)", got)
	}
	if got := m.refFor("password"); got != "2" {
		t.Fatalf("second ref after reset = %q, want 2", got)
	}
}

// TestDiffByRoleName covers the delta keying used by delta-only responses.
func TestDiffByRoleName(t *testing.T) {
	m := NewZeroDOMMapper("")
	before := []contracts.Element{
		{Handle: "1", Role: "button", Name: "Go"},
		{Handle: "2", Role: "textbox", Name: "Email", Value: ""},
	}
	after := []contracts.Element{
		{Handle: "1", Role: "textbox", Name: "Email", Value: "x"},
		{Handle: "2", Role: "button", Name: "Submit"},
	}
	d := m.Diff(
		contracts.PageState{URL: "https://a", Elements: before},
		contracts.PageState{URL: "https://b", Elements: after},
	)
	if len(d.Added) != 1 || d.Added[0].Name != "Submit" {
		t.Errorf("Added = %+v, want one 'Submit'", d.Added)
	}
	if len(d.Removed) != 1 || d.Removed[0].Name != "Go" {
		t.Errorf("Removed = %+v, want one 'Go'", d.Removed)
	}
	if len(d.Changed) != 1 || d.Changed[0].Value != "x" {
		t.Errorf("Changed = %+v, want one with value x", d.Changed)
	}
	if d.FromURL != "https://a" || d.ToURL != "https://b" {
		t.Errorf("URLs = %q -> %q", d.FromURL, d.ToURL)
	}
}
