package contracts

import "testing"

// TestDeepRoundTrip covers the deep-locator handle encoding.
func TestDeepRoundTrip(t *testing.T) {
	steps := []DeepStep{
		{T: "f", S: "iframe:nth-of-type(1)"},
		{T: "s", S: "my-widget:nth-of-type(1)"},
		{T: "e", S: "input:nth-of-type(2)"},
	}
	id := EncodeDeep(steps)
	if id[:len(DeepPrefix)] != DeepPrefix {
		t.Fatalf("identifier %q missing prefix", id)
	}
	got, ok := DecodeDeep(id)
	if !ok {
		t.Fatal("DecodeDeep reported not-a-deep-handle")
	}
	if len(got) != 3 || got[0].T != "f" || got[2].S != "input:nth-of-type(2)" {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
}

func TestDecodeDeepRejectsOthers(t *testing.T) {
	for _, s := range []string{"/html/body/div[1]", "ax:button|Go", "deep:not-json"} {
		if _, ok := DecodeDeep(s); ok {
			t.Errorf("DecodeDeep(%q) should not report a deep handle", s)
		}
	}
}
