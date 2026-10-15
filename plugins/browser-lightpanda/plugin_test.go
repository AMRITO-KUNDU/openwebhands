package browser

import (
	"testing"

	"agentbrowser/contracts"
)

// TestAsJSFunc locks in the fix for the `wait`/`eval` bug: the CDP evaluate path
// calls the script as a function, so a bare expression must be wrapped.
func TestAsJSFunc(t *testing.T) {
	cases := []struct{ in, want string }{
		{"document.title.length > 0", "() => (document.title.length > 0)"},
		{"window.__loggedIn === true", "() => (window.__loggedIn === true)"},
		{"  document.querySelector('#x') !== null  ", "() => (document.querySelector('#x') !== null)"},
		{"() => document.querySelector('#x')", "() => document.querySelector('#x')"},
		{"function () { return true }", "function () { return true }"},
		{"async () => true", "async () => true"},
	}
	for _, c := range cases {
		if got := asJSFunc(c.in); got != c.want {
			t.Errorf("asJSFunc(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSplitAX(t *testing.T) {
	role, name := splitAX("ax:link|Learn more")
	if role != "link" || name != "Learn more" {
		t.Errorf("splitAX = (%q,%q), want (link, Learn more)", role, name)
	}
	role, name = splitAX("ax:button|")
	if role != "button" || name != "" {
		t.Errorf("splitAX = (%q,%q), want (button,)", role, name)
	}
}

// TestAppendCappedConsole covers the watchdog ring buffer.
func TestAppendCappedConsole(t *testing.T) {
	var buf []contracts.ConsoleMessage
	for i := 0; i < 5; i++ {
		buf = appendCappedConsole(buf, contracts.ConsoleMessage{Text: string(rune('a' + i))}, 3)
	}
	if len(buf) != 3 {
		t.Fatalf("len = %d, want 3", len(buf))
	}
	if buf[0].Text != "c" || buf[2].Text != "e" {
		t.Fatalf("buffer = %+v, want c..e", buf)
	}
}
