package browser

import (
	"context"
	"fmt"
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

// TestRetry covers the resilience policy: it re-runs on failure, gives up after
// the budget, and honours context cancellation.
func TestRetry(t *testing.T) {
	ctx := context.Background()

	n := 0
	if err := retry(ctx, 5, func() error {
		n++
		if n < 3 {
			return fmt.Errorf("not yet")
		}
		return nil
	}); err != nil || n != 3 {
		t.Fatalf("err=%v n=%d, want success on attempt 3", err, n)
	}

	calls := 0
	if err := retry(ctx, 2, func() error { calls++; return fmt.Errorf("boom") }); err == nil || calls != 2 {
		t.Fatalf("err=%v calls=%d, want failure after 2 attempts", err, calls)
	}

	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if err := retry(cctx, 3, func() error { return fmt.Errorf("x") }); err == nil {
		t.Fatal("want context error when cancelled")
	}
}
