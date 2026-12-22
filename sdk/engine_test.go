package openwebhands

import (
	"reflect"
	"testing"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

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

func TestSchemaFieldsFromStruct(t *testing.T) {
	type address struct {
		Email string `json:"email"`
		City  string `json:"city,omitempty"`
		Skip  string `json:"-"`
	}
	if got := schemaFields(address{}); !reflect.DeepEqual(got, []string{"email", "city"}) {
		t.Fatalf("got %v; want [email city]", got)
	}
}

func TestMatchFieldFindsTheLabel(t *testing.T) {
	snap := contracts.Snapshot{Elements: []contracts.SnapshotElement{
		{Role: "textbox", Name: "Email address", Value: "hi@example.com"},
		{Role: "textbox", Name: "City", Value: ""},
	}}
	if v, ok := matchField(snap, "email"); !ok || v != "hi@example.com" {
		t.Fatalf("email = %q, ok=%v", v, ok)
	}
	if _, ok := matchField(snap, "postcode"); ok {
		t.Fatal("postcode matched something; it should be missing")
	}
}
