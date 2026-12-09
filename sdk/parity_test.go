package stagehand_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	stagehand "openwebhands/sdk"
)

// The parts of the surface that are not a verb: what a browser is, what a page is
// called, and the two capabilities that live on the context.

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

func TestDomainPolicyBlocksAndAllows(t *testing.T) {
	client, page := live(t)
	ctx := context.Background()
	contexts, err := client.Browser().Context()
	if err != nil {
		t.Fatalf("context: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("allowed"))
	}))
	defer server.Close()
	// The same server, reached by a different hostname, so one can be blocked
	// while the other is not.
	viaLocalhost := strings.Replace(server.URL, "127.0.0.1", "localhost", 1)

	if err := contexts.SetDomainPolicy(ctx, &stagehand.DomainPolicy{BlockedDomains: []string{"localhost"}}); err != nil {
		t.Fatalf("set policy: %v", err)
	}
	_, err = page.Goto(ctx, viaLocalhost, nil)
	if err == nil || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("goto a blocked host: err = %v; want a blocked-domain error", err)
	}
	if _, err := page.Goto(ctx, server.URL, nil); err != nil {
		t.Fatalf("goto an unblocked host: %v", err)
	}

	// An allow-list permits only what is on it.
	if err := contexts.SetDomainPolicy(ctx, &stagehand.DomainPolicy{AllowedDomains: []string{"127.0.0.1"}}); err != nil {
		t.Fatalf("set allow-list: %v", err)
	}
	if _, err := page.Goto(ctx, server.URL, nil); err != nil {
		t.Fatalf("goto an allowed host: %v", err)
	}
	_, err = page.Goto(ctx, viaLocalhost, nil)
	if err == nil || !strings.Contains(err.Error(), "allowed") {
		t.Fatalf("goto a host outside the allow-list: err = %v", err)
	}

	policy, err := contexts.GetDomainPolicy(ctx)
	if err != nil || policy == nil || len(policy.AllowedDomains) != 1 {
		t.Fatalf("get policy = %+v, err = %v", policy, err)
	}

	// Clearing it lets everything through again.
	if err := contexts.SetDomainPolicy(ctx, nil); err != nil {
		t.Fatalf("clear policy: %v", err)
	}
	if _, err := page.Goto(ctx, viaLocalhost, nil); err != nil {
		t.Fatalf("goto after clearing the policy: %v", err)
	}
}

func TestDomainPolicyMatchesSubdomains(t *testing.T) {
	policy := &stagehand.DomainPolicy{AllowedDomains: []string{"example.com"}}
	for _, url := range []string{"https://example.com/", "https://www.example.com/a", "http://api.example.com"} {
		if err := policy.Permits(url); err != nil {
			t.Errorf("%s should be permitted: %v", url, err)
		}
	}
	for _, url := range []string{"https://notexample.com/", "https://example.com.evil.test/"} {
		if err := policy.Permits(url); err == nil {
			t.Errorf("%s should be blocked", url)
		}
	}
	// Pages with no host are not what a domain policy is about.
	if err := policy.Permits("about:blank"); err != nil {
		t.Errorf("about:blank should pass: %v", err)
	}
}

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
