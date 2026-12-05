package stagehand

import (
	"strings"
	"testing"

	"openwebhands/contracts"
)

func element(role, name string, methods ...string) contracts.SnapshotElement {
	return contracts.SnapshotElement{
		Selector:    "/html[1]/body[1]/" + strings.ToLower(role) + "[1]",
		Role:        role,
		Name:        name,
		Description: role + ` "` + name + `"`,
		Methods:     methods,
	}
}

func snapshotOf(els ...contracts.SnapshotElement) contracts.Snapshot {
	snap := contracts.Snapshot{URL: "https://example.test/", Title: "test"}
	for _, e := range els {
		snap.Elements = append(snap.Elements, e)
		if len(e.Methods) > 0 {
			snap.Actions = append(snap.Actions, contracts.Action{
				Selector:    e.Selector,
				Description: e.Description,
				Method:      e.Methods[0],
				Arguments:   []string{},
			})
		}
	}
	return snap
}

func TestRankPrefersTheNamedElement(t *testing.T) {
	snap := snapshotOf(
		element("link", "Sign up", "click"),
		element("button", "Sign in", "click"),
		element("link", "Docs", "click"),
	)
	got := rank("click the Sign in button", snap, 3)
	if len(got) == 0 {
		t.Fatal("no action ranked; expected the Sign in button")
	}
	if !strings.Contains(got[0].Description, "Sign in") {
		t.Fatalf("top action = %q; want the Sign in button", got[0].Description)
	}
	if got[0].Method != "click" {
		t.Fatalf("method = %q; want click", got[0].Method)
	}
}

// The instruction's verb decides which elements are eligible at all: "type"
// must never land on a button, however well the name matches.
func TestRankRefusesAnIneligibleMethod(t *testing.T) {
	snap := snapshotOf(
		element("button", "Email", "click"),
		element("textbox", "Email", "fill", "type"),
	)
	got := rank("type the email", snap, 5)
	if len(got) != 1 {
		t.Fatalf("got %d candidates; want only the textbox", len(got))
	}
	if got[0].Method != "fill" && got[0].Method != "type" {
		t.Fatalf("method = %q; want a typing method", got[0].Method)
	}
}

func TestRankReportsNothingWhenNothingMatches(t *testing.T) {
	snap := snapshotOf(element("button", "Sign in", "click"))
	if got := rank("click the refund button", snap, 5); len(got) != 0 {
		t.Fatalf("got %d candidates for an absent element; want none", len(got))
	}
}

func TestRankKeepsDomOrderOnATie(t *testing.T) {
	first := element("button", "Continue", "click")
	first.Selector = "/html[1]/body[1]/div[1]/button[1]"
	second := element("button", "Continue", "click")
	second.Selector = "/html[1]/body[1]/div[2]/button[1]"
	snap := snapshotOf(first, second)
	got := rank("click continue", snap, 2)
	if len(got) != 2 {
		t.Fatalf("got %d; want 2", len(got))
	}
	if got[0].Selector != first.Selector || got[1].Selector != second.Selector {
		t.Fatalf("tie-break did not preserve DOM order: %q then %q", got[0].Selector, got[1].Selector)
	}
}

func TestTokensDropStopwords(t *testing.T) {
	got := tokens("Click the Sign in button, please")
	want := []string{"sign"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("tokens = %v; want %v", got, want)
	}
}

func TestIntentReadsTheVerb(t *testing.T) {
	if !intent("type the email")["fill"] {
		t.Fatal("type did not imply fill")
	}
	if !intent("click Sign in")["click"] {
		t.Fatal("click did not imply click")
	}
	if len(intent("the email field")) != 0 {
		t.Fatal("a verbless instruction should allow every method")
	}
}
