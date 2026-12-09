package stagehand_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	stagehand "openwebhands/sdk"
	"strings"
	"testing"
)

func TestBrowserAccessors(t *testing.T) {
	client, page := live(t)
	browser := client.Browser()

	if got := browser.Provider(); got != stagehand.BrowserProviderLocal {
		t.Errorf("provider = %q; want local", got)
	}
	if got := browser.Origin(); got != stagehand.BrowserOriginLaunched {
		t.Errorf("origin = %q; want launched", got)
	}
	if got := browser.SessionID(); got != "" {
		t.Errorf("session id = %q; want empty for a local browser", got)
	}
	if browser.Closed() {
		t.Error("a running browser reported itself closed")
	}
	if ref := page.Ref(); ref.PageID != page.PageID() {
		t.Errorf("ref page id = %q; want %q", ref.PageID, page.PageID())
	}

	descriptor := page.Locator("#email").Descriptor()
	if descriptor.Selector != "#email" || descriptor.PageID != page.PageID() {
		t.Errorf("descriptor = %+v", descriptor)
	}
	if indexed := page.Locator("li").Nth(2).Descriptor(); indexed.Nth == nil || *indexed.Nth != 2 {
		t.Errorf("indexed descriptor = %+v; want nth 2", indexed)
	}
}

func TestRefRemembersTitleAndURL(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<title>Ref page</title>ok"))
	}))
	defer server.Close()

	if _, err := page.Goto(ctx, server.URL, nil); err != nil {
		t.Fatalf("goto: %v", err)
	}
	if _, err := page.Title(ctx); err != nil {
		t.Fatalf("title: %v", err)
	}
	ref := page.Ref()
	if ref.Title == nil || *ref.Title != "Ref page" {
		t.Errorf("ref title = %v; want Ref page", ref.Title)
	}
	if ref.URL == nil || !strings.HasPrefix(*ref.URL, "http://127.0.0.1") {
		t.Errorf("ref url = %v", ref.URL)
	}
}
