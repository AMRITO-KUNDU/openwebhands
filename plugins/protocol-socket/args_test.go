package socket

import "testing"

// TestArgFloat covers parsing of CLI-provided numeric args, which arrive as
// strings over the wire but may also be native JSON numbers.
func TestArgFloat(t *testing.T) {
	r := Request{Args: map[string]any{"a": 1.5, "b": "2.5", "c": "nope"}}
	if got := argFloat(r, "a", 0); got != 1.5 {
		t.Errorf("a = %v, want 1.5", got)
	}
	if got := argFloat(r, "b", 0); got != 2.5 {
		t.Errorf("b = %v, want 2.5", got)
	}
	if got := argFloat(r, "c", 9); got != 9 {
		t.Errorf("c = %v, want fallback 9", got)
	}
	if got := argFloat(r, "missing", 7); got != 7 {
		t.Errorf("missing = %v, want default 7", got)
	}
}
