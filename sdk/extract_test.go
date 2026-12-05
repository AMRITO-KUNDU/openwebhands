package stagehand

import (
	"reflect"
	"testing"

	"openwebhands/contracts"
)

type address struct {
	Email string `json:"email"`
	City  string `json:"city,omitempty"`
	Skip  string `json:"-"`
	inner string
}

func TestSchemaFieldsFromStruct(t *testing.T) {
	got := schemaFields(address{})
	if !reflect.DeepEqual(got, []string{"email", "city"}) {
		t.Fatalf("got %v; want [email city]", got)
	}
}

func TestSchemaFieldsFromMap(t *testing.T) {
	got := schemaFields(map[string]any{"price": nil, "title": nil})
	if !reflect.DeepEqual(got, []string{"price", "title"}) {
		t.Fatalf("got %v", got)
	}
}

func TestSchemaFieldsFromNil(t *testing.T) {
	if got := schemaFields(nil); !reflect.DeepEqual(got, []string{"value"}) {
		t.Fatalf("got %v", got)
	}
}

// A field the page does not answer comes back missing, never invented.
func TestMatchFieldFindsTheLabel(t *testing.T) {
	snap := contracts.Snapshot{Elements: []contracts.SnapshotElement{
		{Role: "textbox", Name: "Email address", Value: "hi@example.com"},
		{Role: "textbox", Name: "City", Value: ""},
	}}
	if v, ok := matchField(snap, "email"); !ok || v != "hi@example.com" {
		t.Fatalf("email = %q, ok=%v", v, ok)
	}
	if v, ok := matchField(snap, "city"); !ok || v != "City" {
		t.Fatalf("city = %q, ok=%v; want the label when the field is empty", v, ok)
	}
	if _, ok := matchField(snap, "postcode"); ok {
		t.Fatal("postcode matched something; it should be missing")
	}
}
