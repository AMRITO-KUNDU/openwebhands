package extract

import (
	"context"
	"strings"
	"testing"
)

// TestExtractFindsTheArticle covers the whole point: the words a person came for,
// without the furniture around them.
func TestExtractFindsTheArticle(t *testing.T) {
	body := strings.Repeat("A browser reads the web and shows it to a person. ", 20)
	html := `<html><body>
		<nav>Home About Contact Sign in</nav>
		<article><h1>A web browser</h1><p>` + body + `</p></article>
		<footer>Copyright 2026 — Privacy — Terms</footer>
	</body></html>`

	got, ok := New().Extract(context.Background(), html, "https://example.com/a")
	if !ok {
		t.Fatal("expected the article to be found")
	}
	if !strings.Contains(got, "reads the web") {
		t.Errorf("the article body is missing from the result")
	}
	if strings.Contains(got, "Privacy") {
		t.Errorf("the footer leaked into the result: %q", got)
	}
}

// TestExtractRefusesAScreenWithNoContent: an application screen has no main
// content, and saying so is what lets the caller fall back to the raw page text
// instead of returning a fragment and calling it a read.
func TestExtractRefusesAScreenWithNoContent(t *testing.T) {
	html := `<html><body><button>Save</button><input placeholder="Name"></body></html>`
	if got, ok := New().Extract(context.Background(), html, "https://example.com/app"); ok {
		t.Errorf("expected no main content for an app screen, got %q", got)
	}
}

// TestExtractHandlesNothingGracefully covers the inputs a browser hands over on a
// blank or still-loading page.
func TestExtractHandlesNothingGracefully(t *testing.T) {
	e := New()
	for _, html := range []string{"", "   ", "<html></html>"} {
		if _, ok := e.Extract(context.Background(), html, "https://example.com"); ok {
			t.Errorf("expected false for %q", html)
		}
	}
}

// TestExtractRespectsCancellation: extraction is CPU work on a page that may be a
// megabyte, so a cancelled call must not keep going.
func TestExtractRespectsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	html := `<html><body><article><p>` + strings.Repeat("word ", 500) + `</p></article></body></html>`
	if _, ok := New().Extract(ctx, html, "https://example.com"); ok {
		t.Error("expected false when the context is already cancelled")
	}
}
