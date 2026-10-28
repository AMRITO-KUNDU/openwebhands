package main

import "testing"

func TestInteractionCommandsAreExposedByCLI(t *testing.T) {
	for _, verb := range []string{"hover", "keys", "scroll"} {
		if !clientVerbs[verb] {
			t.Errorf("%s is implemented by the protocol but not registered as a CLI verb", verb)
		}
	}
}

func TestScrollIsEncodedByCLI(t *testing.T) {
	req := buildRequest("scroll", []string{"800"})
	if req.Op != "scroll" {
		t.Fatalf("operation = %q, want scroll", req.Op)
	}
	if got, ok := req.Args["dy"].(float64); !ok || got != 800 {
		t.Fatalf("dy = %#v, want 800", req.Args["dy"])
	}
}

func TestKeysIsEncodedByCLI(t *testing.T) {
	req := buildRequest("keys", []string{"Enter"})
	if got, ok := req.Args["keys"].(string); !ok || got != "Enter" {
		t.Fatalf("keys = %#v, want Enter", req.Args["keys"])
	}
}
