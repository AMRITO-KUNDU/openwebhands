package dommapper

import (
	"reflect"
	"testing"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

func TestMethodsFor(t *testing.T) {
	cases := []struct {
		role, tag, typ string
		want           []string
	}{
		{"button", "button", "", []string{"click"}},
		{"link", "a", "", []string{"click"}},
		{"textbox", "input", "text", []string{"fill", "type"}},
		{"checkbox", "input", "checkbox", []string{"click", "check"}},
		{"combobox", "select", "", []string{"select"}},
		{"", "input", "file", []string{"upload"}},
		{"", "textarea", "", []string{"fill", "type"}},
		{"", "div", "", nil},
	}
	for _, c := range cases {
		if got := methodsFor(c.role, c.tag, c.typ); !reflect.DeepEqual(got, c.want) {
			t.Errorf("methodsFor(%q,%q,%q) = %v; want %v", c.role, c.tag, c.typ, got, c.want)
		}
	}
}

// The description is what a caller reads to choose between two similar elements,
// so it must carry the name whenever the page has one.
func TestDescribe(t *testing.T) {
	got := describe(contracts.SnapshotElement{Role: "button", Name: "Sign in"})
	if got != `button "Sign in"` {
		t.Errorf("got %q", got)
	}
	got = describe(contracts.SnapshotElement{Role: "textbox", Type: "email"})
	if got != "textbox[type=email]" {
		t.Errorf("got %q", got)
	}
	got = describe(contracts.SnapshotElement{Tag: "div"})
	if got != "div" {
		t.Errorf("got %q", got)
	}
}
