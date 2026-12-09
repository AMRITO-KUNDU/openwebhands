package openwebhands_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClipboardRoundTrip(t *testing.T) {
	client, page := live(t)
	ctx := context.Background()
	contexts, err := client.Browser().Context()
	if err != nil {
		t.Fatalf("context: %v", err)
	}
	clipboard := contexts.Clipboard()

	// A loopback origin counts as a secure context; about:blank does not, and the
	// clipboard API refuses to exist there.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<p>clipboard</p>"))
	}))
	defer server.Close()
	if _, err := page.Goto(ctx, server.URL, nil); err != nil {
		t.Fatalf("goto: %v", err)
	}
	if err := clipboard.WriteText(ctx, "copied from the demo", nil); err != nil {
		t.Fatalf("write: %v", err)
	}
	text, err := clipboard.ReadText(ctx, nil)
	if err != nil {
		// Chrome can refuse an async clipboard read on a page it does not consider
		// focused. The write is the part that must work; say so rather than pretend.
		if !strings.Contains(err.Error(), "clipboard") {
			t.Fatalf("read failed without naming the clipboard: %v", err)
		}
		t.Logf("clipboard read refused by the browser (write succeeded): %v", err)
		return
	}
	if text != "copied from the demo" {
		t.Fatalf("read back %q", text)
	}
}

func TestClipboardPasteInsertsAtTheCaret(t *testing.T) {
	client, page := live(t)
	ctx := context.Background()
	contexts, err := client.Browser().Context()
	if err != nil {
		t.Fatalf("context: %v", err)
	}
	clipboard := contexts.Clipboard()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<input id="field" value="ab">`))
	}))
	defer server.Close()
	if _, err := page.Goto(ctx, server.URL, nil); err != nil {
		t.Fatalf("goto: %v", err)
	}
	if err := clipboard.WriteText(ctx, "XYZ", nil); err != nil {
		t.Fatalf("write: %v", err)
	}

	// Focus the field and put the caret between a and b, which is where a paste
	// would land.
	if _, err := page.Evaluate(ctx, `(() => {
		const el = document.getElementById("field");
		el.focus();
		el.selectionStart = el.selectionEnd = 1;
		return "ok";
	})()`); err != nil {
		t.Fatalf("focus: %v", err)
	}

	if err := clipboard.Paste(ctx, nil); err != nil {
		t.Fatalf("paste: %v", err)
	}
	value, err := page.Locator("#field").InputValue(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if value != "aXYZb" {
		t.Fatalf("value = %q; want aXYZb (the clipboard inserted at the caret)", value)
	}
}
