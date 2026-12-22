package browser

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// TestAsJSFunc locks in the fix for the `wait`/`eval` bug: the CDP evaluate path
// calls the script as a function, so a bare expression must be wrapped.
func TestAsJSFunc(t *testing.T) {
	cases := []struct{ in, want string }{
		{"document.title.length > 0", "() => (document.title.length > 0)"},
		{"window.__loggedIn === true", "() => (window.__loggedIn === true)"},
		{"  document.querySelector('#x') !== null  ", "() => (document.querySelector('#x') !== null)"},
		// A genuine function is passed through.
		{"() => document.querySelector('#x')", "() => document.querySelector('#x')"},
		{"(a, b) => a + b", "(a, b) => a + b"},
		{"function () { return true }", "function () { return true }"},
		{"async () => true", "async () => true"},
		{"(() => { return 1 })", "(() => { return 1 })"},
		// An expression that merely contains an arrow is not a function.
		{"Array.from(document.querySelectorAll('a')).map(v => v.innerText)", "() => (Array.from(document.querySelectorAll('a')).map(v => v.innerText))"},
		// A parenthesized object literal is also an expression, not a function.
		{"({baseline: 1})", "() => (({baseline: 1}))"},
		// An IIFE is an expression, not a function.
		{"(() => { const x = 1; return x; })()", "() => ((() => { const x = 1; return x; })())"},
		{"(() => 1)()", "() => ((() => 1)())"},
	}
	for _, c := range cases {
		if got := asJSFunc(c.in); got != c.want {
			t.Errorf("asJSFunc(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestScanFrameRejectsNilPage(t *testing.T) {
	var out []contracts.DeepElement
	if err := (&CDPTab{}).scanFrame(context.Background(), nil, nil, 0, "", &out); err == nil {
		t.Fatal("scanFrame(nil) should return an error")
	}
}

func TestScanFrameIncludesLiveGenericTargetsWithoutDuplicateAncestors(t *testing.T) {
	for _, fragment := range []string{
		`el.getAttribute('data-owh-live') === '1'`,
		`tag !== 'html' && tag !== 'body'`,
		`hasSameNameLiveDescendant`,
	} {
		if !strings.Contains(scanFrameJS, fragment) {
			t.Errorf("scanFrameJS is missing live-target rule %q", fragment)
		}
	}
}

func TestRecoverFramePanic(t *testing.T) {
	err := recoverFramePanic(func() error {
		panic("frame execution context was detached")
	})
	if err == nil || err.Error() != "frame scan interrupted: frame execution context was detached" {
		t.Fatalf("recoverFramePanic() = %v, want a frame-scan error", err)
	}
}

func TestSplitAX(t *testing.T) {
	role, name, nth := splitAX("ax:link|Learn more")
	if role != "link" || name != "Learn more" {
		t.Errorf("splitAX = (%q,%q), want (link, Learn more)", role, name)
	}
	role, name, nth = splitAX("ax:button|")
	if role != "button" || name != "" || nth != 1 {
		t.Errorf("splitAX = (%q,%q,%d), want (button, , 1)", role, name, nth)
	}
	// Two buttons both named "Submit" are addressable separately.
	role, name, nth = splitAX("ax:button|Submit#2")
	if role != "button" || name != "Submit" || nth != 2 {
		t.Errorf("splitAX = (%q,%q,%d), want (button, Submit, 2)", role, name, nth)
	}
}

func TestCoverClassification(t *testing.T) {
	for _, tc := range []struct {
		cover string
		want  string
	}{
		{"div \"paint\"|0", "0"},
		{"a \"same destination\"|1", "1"},
		{"button \"different action\"|2", "2"},
	} {
		if got := coverOf(tc.cover); got != tc.want {
			t.Errorf("coverOf(%q) = %q, want %q", tc.cover, got, tc.want)
		}
	}
	if got := stripCover(`div "paint"|0`); got != `div "paint"` {
		t.Errorf("stripCover() = %q, want %q", got, `div "paint"`)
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
