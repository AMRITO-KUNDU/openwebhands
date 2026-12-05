package stagehand

import (
	"reflect"
	"testing"
)

func TestExpandSubstitutes(t *testing.T) {
	got := expand("type %user% / %pass%", map[string]VariableValue{"user": "me", "pass": 1234})
	if got != "type me / 1234" {
		t.Fatalf("got %q", got)
	}
}

// An unknown name stays as a literal: a typo should show up in the instruction
// rather than silently typing nothing.
func TestExpandLeavesUnknownPlaceholders(t *testing.T) {
	got := expand("type %nope%", map[string]VariableValue{"other": "x"})
	if got != "type %nope%" {
		t.Fatalf("got %q; want the placeholder untouched", got)
	}
}

func TestPlaceholderNames(t *testing.T) {
	got := placeholderNames("fill %email% and %password%")
	if !reflect.DeepEqual(got, []string{"email", "password"}) {
		t.Fatalf("got %v", got)
	}
}

func TestDeriveArguments(t *testing.T) {
	cases := []struct {
		instruction string
		method      string
		want        []string
	}{
		{"fill the email field with hi@example.com", "fill", []string{"hi@example.com"}},
		{`type "hello world" into the search`, "fill", []string{"hello world"}},
		{"type hello into the search box", "fill", []string{"hello"}},
		{"press Enter", "press", []string{"Enter"}},
		{"go to example.com", "goto", []string{"example.com"}},
		{"click the Sign in button", "click", nil},
	}
	for _, c := range cases {
		a := Action{Selector: "/x", Method: c.method}
		deriveArguments(c.instruction, &a)
		if !reflect.DeepEqual(a.Arguments, c.want) {
			t.Errorf("%q (%s): arguments = %v; want %v", c.instruction, c.method, a.Arguments, c.want)
		}
	}
}

func TestDeriveArgumentsKeepsCallerArguments(t *testing.T) {
	a := Action{Selector: "/x", Method: "fill", Arguments: []string{"mine"}}
	deriveArguments("fill the email with theirs", &a)
	if len(a.Arguments) != 1 || a.Arguments[0] != "mine" {
		t.Fatalf("arguments = %v; want the caller's", a.Arguments)
	}
}

func TestSplitPlan(t *testing.T) {
	got := splitPlan("fill the email then click submit")
	if !reflect.DeepEqual(got, []string{"fill the email", "click submit"}) {
		t.Fatalf("got %v", got)
	}
}
