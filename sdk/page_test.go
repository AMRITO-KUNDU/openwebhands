package openwebhands_test

import (
	"context"
	"github.com/AMRITO-KUNDU/openwebhands/sdk"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPDFRenders(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<h1>Invoice</h1><p>Total: 42</p>`)

	pdf, err := page.PDF(ctx, &openwebhands.PagePDFOptions{Format: ptr("A4")})
	if err != nil {
		t.Fatalf("pdf: %v", err)
	}
	if !strings.HasPrefix(string(pdf), "%PDF") {
		t.Fatalf("pdf does not start with %%PDF: %q", string(pdf[:min(16, len(pdf))]))
	}
	if len(pdf) < 500 {
		t.Fatalf("pdf is %d bytes; that is not a document", len(pdf))
	}
}

func TestSetViewportSize(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	if err := page.SetViewportSize(ctx, openwebhands.PageViewportSize{Width: 400, Height: 800}); err != nil {
		t.Fatalf("set viewport: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "innerWidth"); string(got) != "400" {
		t.Fatalf("innerWidth = %s; want 400", got)
	}
	// Back to something roomy so later tests are not laid out for a phone.
	if err := page.SetViewportSize(ctx, openwebhands.PageViewportSize{Width: 1280, Height: 800}); err != nil {
		t.Fatalf("set viewport back: %v", err)
	}
}

func TestAddInitScriptRunsOnTheNextDocument(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	if err := page.AddInitScript(ctx, "window.__init = 'patched';"); err != nil {
		t.Fatalf("add init script: %v", err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<title>after</title>ok"))
	}))
	defer server.Close()

	if _, err := page.Goto(ctx, server.URL, nil); err != nil {
		t.Fatalf("goto: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "window.__init || ''"); !strings.Contains(string(got), "patched") {
		t.Fatalf("init script did not run: window.__init = %s", got)
	}
}

func TestSetExtraHTTPHeaders(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("token=" + r.Header.Get("X-Agent-Token")))
	}))
	defer server.Close()

	if err := page.SetExtraHTTPHeaders(ctx, map[string]string{"X-Agent-Token": "abc123"}); err != nil {
		t.Fatalf("set headers: %v", err)
	}
	if _, err := page.Goto(ctx, server.URL, nil); err != nil {
		t.Fatalf("goto: %v", err)
	}
	body, err := page.Evaluate(ctx, "document.body.innerText")
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if !strings.Contains(string(body), "abc123") {
		t.Fatalf("header did not arrive: %s", body)
	}
}

func TestResponseHeadersAndBody(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Test", "yes")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"invoice":42}`))
	}))
	defer server.Close()

	response, err := page.Goto(ctx, server.URL, nil)
	if err != nil {
		t.Fatalf("goto: %v", err)
	}
	if response == nil {
		t.Fatal("goto returned no response for an HTTP page")
	}
	if response.Status() != http.StatusCreated || !response.OK() {
		t.Fatalf("status = %d, ok = %v; want 201", response.Status(), response.OK())
	}
	if got := response.Headers()["X-Test"]; got != "yes" {
		t.Fatalf("X-Test header = %q; want yes (headers: %v)", got, response.Headers())
	}
	if response.MimeType() != "application/json" {
		t.Errorf("mime type = %q", response.MimeType())
	}
	body, err := response.Body(ctx)
	if err != nil {
		t.Fatalf("body: %v", err)
	}
	if string(body) != `{"invoice":42}` {
		t.Fatalf("body = %q", body)
	}
	var decoded struct {
		Invoice int `json:"invoice"`
	}
	if err := response.JSON(ctx, &decoded); err != nil {
		t.Fatalf("json: %v", err)
	}
	if decoded.Invoice != 42 {
		t.Fatalf("decoded invoice = %d", decoded.Invoice)
	}
}

func TestPageScrollAndWaitForFunction(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<div style="height:3000px">tall</div>`)

	if err := page.Scroll(ctx, 0, 600); err != nil {
		t.Fatalf("scroll: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "Math.round(window.scrollY)"); string(got) != "600" {
		t.Fatalf("scrollY = %s; want 600", got)
	}

	if _, err := page.Evaluate(ctx, `(() => { setTimeout(() => { window.__ready = true; }, 200); return "scheduled"; })()`); err != nil {
		t.Fatalf("schedule: %v", err)
	}
	if err := page.WaitForFunction(ctx, "window.__ready === true", &openwebhands.PageWaitForFunctionOptions{Timeout: ptr(5000.0)}); err != nil {
		t.Fatalf("wait for function: %v", err)
	}
}

// The snapshot has to see into iframes, because that is where sign-in and
// payment forms live. Both a same-origin frame and a cross-origin one, since the
// second is the case a script in the parent cannot reach.
