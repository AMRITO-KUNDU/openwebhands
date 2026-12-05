package stagehand_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	stagehand "openwebhands/sdk"
)

// These tests drive a real Chrome or Chromium. They are the only proof that the
// surface works end to end: a snapshot that produces XPaths, a Locator that
// clicks the element those XPaths name, and a result whose JSON is Stagehand's.
//
// They skip when no browser is on PATH, so a laptop without Chrome still runs
// `go test ./...`.

const testPage = `<h1>Sign in</h1>` +
	`<button onclick="window.__clicked=true">Sign in</button>` +
	`<a href="#docs">Docs</a>` +
	`<input aria-label="Email" oninput="window.__typed=this.value">` +
	`<select aria-label="Language"><option>en</option><option>fr</option></select>`

func ptr[T any](v T) *T { return &v }

func findBrowser(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	t.Skip("no Chrome or Chromium on PATH")
	return ""
}

func live(t *testing.T) (*stagehand.Stagehand, *stagehand.Page) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping the browser test in -short mode")
	}
	ctx := context.Background()

	launch := func() (*stagehand.Browser, error) {
		return stagehand.LaunchLocalBrowser(ctx, &stagehand.LocalBrowserLaunchOptions{
			ExecutablePath:  findBrowser(t),
			Headless:        true,
			ChromiumSandbox: ptr(false),
			Args:            []string{"disable-dev-shm-usage"},
		})
	}
	browser, err := launch()
	if err != nil {
		// A launch under contention can fail for reasons that do not recur; one
		// retry keeps a loaded runner from failing the suite on a coin flip.
		time.Sleep(500 * time.Millisecond)
		browser, err = launch()
	}
	if err != nil {
		t.Fatalf("launch: %v", err)
	}
	t.Cleanup(func() { _ = browser.Close(context.Background()) })

	client, err := stagehand.Create(ctx, stagehand.CreateOptions{
		Browser:            browser,
		DOMSettleTimeoutMs: ptr(30000),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _ = client.Close(context.Background()) })

	bctx, err := browser.Context()
	if err != nil {
		t.Fatalf("context: %v", err)
	}
	pages, err := bctx.Pages(ctx)
	if err != nil || len(pages) == 0 {
		t.Fatalf("pages: %v", err)
	}
	page := pages[0]
	if _, err := page.Goto(ctx, "about:blank", nil); err != nil {
		t.Fatalf("goto: %v", err)
	}
	js := fmt.Sprintf(`(() => { document.body.innerHTML = %s; return "ok"; })()`, strconv.Quote(testPage))
	if _, err := page.Evaluate(ctx, js); err != nil {
		t.Fatalf("write the test page: %v", err)
	}
	return client, page
}

func TestObserveReturnsStagehandActions(t *testing.T) {
	client, _ := live(t)
	ctx := context.Background()

	observed, err := client.Observe(ctx, nil, nil)
	if err != nil {
		t.Fatalf("observe: %v", err)
	}
	if len(observed.Data) < 4 {
		t.Fatalf("found %d actions, want at least 4: %+v", len(observed.Data), observed.Data)
	}
	for _, a := range observed.Data {
		if !strings.HasPrefix(a.Selector, "/html") {
			t.Errorf("selector %q is not an absolute XPath", a.Selector)
		}
		if a.Description == "" {
			t.Errorf("action with no description: %+v", a)
		}
	}
	if observed.Metadata.Cache.Status != stagehand.CacheStatusDISABLED {
		t.Errorf("cache status = %q; want DISABLED", observed.Metadata.Cache.Status)
	}
}

func TestObservePicksTheNamedElement(t *testing.T) {
	client, _ := live(t)
	ctx := context.Background()

	instruction := "click the Sign in button"
	observed, err := client.Observe(ctx, &instruction, nil)
	if err != nil {
		t.Fatalf("observe: %v", err)
	}
	if len(observed.Data) == 0 {
		t.Fatal("observe returned nothing for a button that is on the page")
	}
	if observed.Data[0].Method != "click" {
		t.Errorf("method = %q; want click", observed.Data[0].Method)
	}
	if !strings.Contains(observed.Data[0].Description, "Sign in") {
		t.Errorf("top action = %q; want the Sign in button", observed.Data[0].Description)
	}
}

func TestActReturnsAStagehandResult(t *testing.T) {
	client, page := live(t)
	ctx := context.Background()

	acted, err := client.Act(ctx, stagehand.ActInstruction("click the Sign in button"), nil)
	if err != nil {
		t.Fatalf("act: %v", err)
	}
	if !acted.Data.Success {
		t.Fatalf("act reported failure: %s", acted.Data.Message)
	}
	if len(acted.Data.Actions) != 1 {
		t.Fatalf("actions = %d; want 1", len(acted.Data.Actions))
	}
	if acted.Data.ActionDescription == "" || acted.Data.Message == "" {
		t.Errorf("empty message or description: %+v", acted.Data)
	}
	if acted.Metadata.Cache.Status != stagehand.CacheStatusDISABLED {
		t.Errorf("cache status = %q; want DISABLED", acted.Metadata.Cache.Status)
	}
	if got, _ := page.Evaluate(ctx, "window.__clicked === true"); string(got) != "true" {
		t.Fatalf("the button was not clicked (window.__clicked = %s)", got)
	}
}

func TestActReportsNoMatchAsAnError(t *testing.T) {
	client, _ := live(t)
	ctx := context.Background()

	_, err := client.Act(ctx, stagehand.ActInstruction("click the refund button"), nil)
	if err == nil {
		t.Fatal("act claimed success on an element that is not there")
	}
	if !errors.Is(err, stagehand.ErrNoMatch) {
		t.Fatalf("error = %v; want ErrNoMatch", err)
	}
}

// The deterministic half: a selector from observe, used without any instruction.
func TestLocatorActsWithoutAnInstruction(t *testing.T) {
	client, page := live(t)
	ctx := context.Background()

	observed, err := client.Observe(ctx, nil, nil)
	if err != nil || len(observed.Data) == 0 {
		t.Fatalf("observe: %v", err)
	}

	var button, email *stagehand.PageLocator
	for _, a := range observed.Data {
		switch {
		case strings.Contains(a.Description, "Sign in") && a.Method == "click":
			button = page.Locator(a.Selector)
		case strings.Contains(a.Description, "Email"):
			email = page.Locator(a.Selector)
		}
	}
	if button == nil || email == nil {
		t.Fatalf("observe did not return both controls: %+v", observed.Data)
	}

	if err := button.Click(ctx, nil); err != nil {
		t.Fatalf("click: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "window.__clicked === true"); string(got) != "true" {
		t.Fatal("the button was not clicked")
	}

	if err := email.Fill(ctx, "hi@example.com", nil); err != nil {
		t.Fatalf("fill: %v", err)
	}
	if got, err := email.InputValue(ctx); err != nil || got != "hi@example.com" {
		t.Fatalf("value = %q, err = %v", got, err)
	}
	if visible, err := email.IsVisible(ctx); err != nil || !visible {
		t.Fatalf("visible = %v, err = %v", visible, err)
	}
	if count, err := email.Count(ctx); err != nil || count != 1 {
		t.Fatalf("count = %d, err = %v", count, err)
	}
	if text, err := button.Text(ctx); err != nil || text != "Sign in" {
		t.Fatalf("text = %q, err = %v", text, err)
	}
}

func TestExtractAndTheGenericForm(t *testing.T) {
	client, page := live(t)
	ctx := context.Background()

	observed, err := client.Observe(ctx, nil, nil)
	if err != nil {
		t.Fatalf("observe: %v", err)
	}
	for _, a := range observed.Data {
		if strings.Contains(a.Description, "Email") {
			if err := page.Locator(a.Selector).Fill(ctx, "hi@example.com", nil); err != nil {
				t.Fatalf("fill: %v", err)
			}
		}
	}

	result, err := client.Extract(ctx, "the email address", map[string]any{"email": ""}, nil)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if !strings.Contains(string(result.Data), "hi@example.com") {
		t.Fatalf("extract data = %s; want the typed value", result.Data)
	}

	type contact struct {
		Email string `json:"email"`
	}
	typed, err := stagehand.Extract[contact](ctx, client, "the email address", nil)
	if err != nil {
		t.Fatalf("generic extract: %v", err)
	}
	if typed.Data.Email != "hi@example.com" {
		t.Fatalf("typed email = %q", typed.Data.Email)
	}
}

func TestGotoReturnsTheResponse(t *testing.T) {
	client, page := live(t)
	ctx := context.Background()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<title>served</title><p>hello</p>"))
	}))
	defer server.Close()

	response, err := page.Goto(ctx, server.URL, nil)
	if err != nil {
		t.Fatalf("goto: %v", err)
	}
	if response == nil {
		t.Fatal("goto returned no response for an HTTP page")
	}
	if response.Status() != 200 || !response.OK() {
		t.Fatalf("status = %d; want 200", response.Status())
	}
	if !strings.HasPrefix(response.URL(), server.URL) {
		t.Fatalf("response URL = %q", response.URL())
	}
	title, err := page.Title(ctx)
	if err != nil || title != "served" {
		t.Fatalf("title = %q, err = %v", title, err)
	}
	_ = client
}

func TestPagesAndNewPage(t *testing.T) {
	client, _ := live(t)
	ctx := context.Background()
	bctx, err := client.Browser().Context()
	if err != nil {
		t.Fatalf("context: %v", err)
	}
	before, err := bctx.Pages(ctx)
	if err != nil {
		t.Fatalf("pages: %v", err)
	}
	second, err := bctx.NewPage(ctx)
	if err != nil {
		t.Fatalf("new page: %v", err)
	}
	after, err := bctx.Pages(ctx)
	if err != nil {
		t.Fatalf("pages: %v", err)
	}
	if len(after) != len(before)+1 {
		t.Fatalf("pages = %d; want %d", len(after), len(before)+1)
	}
	if err := second.Close(ctx); err != nil {
		t.Fatalf("close page: %v", err)
	}
	time.Sleep(100 * time.Millisecond)
	closed, err := bctx.Pages(ctx)
	if err != nil {
		t.Fatalf("pages: %v", err)
	}
	if len(closed) != len(before) {
		t.Fatalf("pages after close = %d; want %d", len(closed), len(before))
	}
}

func TestLaunchRefusesOptionsItCannotHonour(t *testing.T) {
	ctx := context.Background()
	_, err := stagehand.LaunchLocalBrowser(ctx, &stagehand.LocalBrowserLaunchOptions{Devtools: true})
	if err == nil {
		t.Fatal("Devtools was accepted; it should be refused by name")
	}
	if !strings.Contains(err.Error(), "Devtools") {
		t.Fatalf("error = %v; want it to name Devtools", err)
	}
}
