package contracts

import "testing"

// TestDeepRoundTrip covers the deep-locator handle encoding, including a
// cross-origin frame hop.
func TestDeepRoundTrip(t *testing.T) {
	p := DeepPath{
		Frames: []string{"iframe:nth-of-type(1)", "iframe:nth-of-type(2)"},
		Steps: []DeepStep{
			{T: "s", S: "my-widget:nth-of-type(1)"},
			{T: "e", S: "input:nth-of-type(2)"},
		},
	}
	id := EncodeDeep(p)
	if id[:len(DeepPrefix)] != DeepPrefix {
		t.Fatalf("identifier %q missing prefix", id)
	}
	got, ok := DecodeDeep(id)
	if !ok {
		t.Fatal("DecodeDeep reported not-a-deep-handle")
	}
	if len(got.Frames) != 2 || len(got.Steps) != 2 {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
	if got.Frames[1] != "iframe:nth-of-type(2)" || got.Steps[1].S != "input:nth-of-type(2)" {
		t.Fatalf("round-trip values mismatch: %+v", got)
	}
}

func TestDecodeDeepRejectsOthers(t *testing.T) {
	for _, s := range []string{"/html/body/div[1]", "ax:button|Go", "deep:not-json"} {
		if _, ok := DecodeDeep(s); ok {
			t.Errorf("DecodeDeep(%q) should not report a deep handle", s)
		}
	}
}
