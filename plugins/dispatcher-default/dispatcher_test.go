package dispatcher

import "testing"

// TestLooksStale decides when a failure is worth re-finding the element for. Get
// this wrong in one direction and a dead handle is never healed; wrong in the
// other and every real failure — an occluded button, a disabled control — gets a
// pointless second attempt that finds the same problem.
func TestLooksStale(t *testing.T) {
	stale := []string{
		"handle not found",
		"after 3 attempts: deep element not found",
		"no element with role=\"button\" name=\"Save\"",
		"no matches",
		"the element is no longer attached",
	}
	for _, m := range stale {
		if !looksStale(m) {
			t.Errorf("expected %q to be treated as a dead handle", m)
		}
	}
	real := []string{
		"not clicked: div \"Overlay\" covers it at the click point",
		"element is not enabled",
		"\"Submit\" matches 2 elements, so I have not acted",
		"timed out waiting for the element to be visible",
	}
	for _, m := range real {
		if looksStale(m) {
			t.Errorf("expected %q NOT to be treated as a dead handle", m)
		}
	}
}
