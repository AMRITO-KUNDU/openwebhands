package stagehand_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Their tree nests a frame's contents under the iframe; so does ours now.
func TestSnapshotNestsFrameContent(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<h1>Checkout</h1><iframe id="same" srcdoc="<button>Apply coupon</button>"></iframe>`))
	}))
	defer host.Close()
	if _, err := page.Goto(ctx, host.URL, nil); err != nil {
		t.Fatalf("goto: %v", err)
	}
	time.Sleep(900 * time.Millisecond) // let the frame load

	tree, err := page.Snapshot(ctx, nil)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	lines := strings.Split(tree.FormattedTree, "\n")
	frame, child := -1, -1
	for i, line := range lines {
		if strings.Contains(line, "] iframe") {
			frame = i
		}
		if frame >= 0 && strings.Contains(line, "Apply coupon") {
			child = i
			break
		}
	}
	if frame < 0 {
		t.Fatalf("no iframe line in the tree:\n%s", tree.FormattedTree)
	}
	if child < 0 {
		t.Fatalf("the frame's button is not in the tree:\n%s", tree.FormattedTree)
	}
	if !strings.HasPrefix(lines[child], "  ") {
		t.Fatalf("the frame's content is not indented under it:\n%s", tree.FormattedTree)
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
