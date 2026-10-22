package mapper

import "testing"

// TestDescribe locks in how an element is put into words: the thing a person
// reads when deciding what to act on.
func TestDescribe(t *testing.T) {
	cases := []struct{ role, name, value, want string }{
		{"button", "Sign in", "", `button "Sign in"`},
		{"textbox", "Email", "", `textbox "Email"`},
		{"textbox", "Email", "a@b.c", `textbox "Email" = "a@b.c"`},
		{"textbox", "", "typed", `textbox = "typed"`},
		{"form", "", "", "form"},
	}
	for _, c := range cases {
		if got := describe(c.role, c.name, c.value); got != c.want {
			t.Errorf("describe(%q,%q,%q) = %q, want %q", c.role, c.name, c.value, got, c.want)
		}
	}
}

// TestAffordance: the difference between "button" and knowing what it does.
func TestAffordance(t *testing.T) {
	cases := []struct{ role, want string }{
		{"textbox", "type here"},
		{"combobox", "choose a value"},
		{"checkbox", "toggle"},
		{"button", "click"},
		// A link's affordance is its destination, not the words "follows a link";
		// with no URL on the node there is nothing worth adding.
		{"link", ""},
		{"paragraph", ""},
	}
	for _, c := range cases {
		if got := affordance(c.role, axFullNode{}); got != c.want {
			t.Errorf("affordance(%q) = %q, want %q", c.role, got, c.want)
		}
	}
	popup := axFullNode{Properties: []axProperty{{Name: "hasPopup", Value: axValue{Value: "menu"}}}}
	if got := affordance("button", popup); got != "opens a menu" {
		t.Errorf("popup button = %q, want %q", got, "opens a menu")
	}
}

// TestStateOf: what a person can see at a glance.
func TestStateOf(t *testing.T) {
	n := axFullNode{
		Role:  axValue{Value: "textbox"},
		Value: axValue{Value: ""},
		Properties: []axProperty{
			{Name: "required", Value: axValue{Value: "true"}},
			{Name: "disabled", Value: axValue{Value: "true"}},
		},
	}
	got := stateOf(n)
	for _, want := range []string{"required", "disabled", "empty"} {
		if !contains(got, want) {
			t.Errorf("stateOf = %q, missing %q", got, want)
		}
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && indexOf(s, sub) >= 0)
}
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
