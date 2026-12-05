package stagehand_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	stagehand "openwebhands/sdk"
)

// The page and locator capabilities, driven against a real browser: the things
// that make this a browser rather than a scraper.

func setPage(t *testing.T, page *stagehand.Page, html string) {
	t.Helper()
	js := fmt.Sprintf(`(() => { document.body.innerHTML = %s; return "ok"; })()`, quote(html))
	if _, err := page.Evaluate(context.Background(), js); err != nil {
		t.Fatalf("write the test page: %v", err)
	}
}

func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func TestPDFRenders(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<h1>Invoice</h1><p>Total: 42</p>`)

	pdf, err := page.PDF(ctx, &stagehand.PagePDFOptions{Format: ptr("A4")})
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

	if err := page.SetViewportSize(ctx, stagehand.PageViewportSize{Width: 400, Height: 800}); err != nil {
		t.Fatalf("set viewport: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "innerWidth"); string(got) != "400" {
		t.Fatalf("innerWidth = %s; want 400", got)
	}
	// Back to something roomy so later tests are not laid out for a phone.
	if err := page.SetViewportSize(ctx, stagehand.PageViewportSize{Width: 1280, Height: 800}); err != nil {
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

func TestCookies(t *testing.T) {
	client, _ := live(t)
	ctx := context.Background()
	bctx, err := client.Browser().Context()
	if err != nil {
		t.Fatalf("context: %v", err)
	}

	if err := bctx.ClearCookies(ctx); err != nil {
		t.Fatalf("clear: %v", err)
	}
	if err := bctx.AddCookies(ctx, []stagehand.Cookie{
		{Name: "session", Value: "abc", Domain: "127.0.0.1", Path: "/"},
	}); err != nil {
		t.Fatalf("add: %v", err)
	}
	cookies, err := bctx.Cookies(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var found bool
	for _, c := range cookies {
		if c.Name == "session" && c.Value == "abc" {
			found = true
		}
	}
	if !found {
		t.Fatalf("the cookie is not there: %+v", cookies)
	}
	if err := bctx.ClearCookies(ctx); err != nil {
		t.Fatalf("clear again: %v", err)
	}
	after, err := bctx.Cookies(ctx)
	if err != nil {
		t.Fatalf("list after clear: %v", err)
	}
	for _, c := range after {
		if c.Name == "session" {
			t.Fatalf("the cookie survived a clear: %+v", c)
		}
	}
}

func TestLocatorReadsAndMovesTheElement(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	setPage(t, page, `<div id="tall" style="height:2000px"></div>`+
		`<label><input type="checkbox" id="agree"> Agree</label>`+
		`<p id="rich">Hello <b>world</b></p>`)

	rich := page.Locator("#rich")
	if html, err := rich.InnerHTML(ctx); err != nil || !strings.Contains(html, "<b>world</b>") {
		t.Fatalf("innerHTML = %q, err = %v", html, err)
	}
	if text, err := rich.TextContent(ctx); err != nil || text != "Hello world" {
		t.Fatalf("textContent = %q, err = %v", text, err)
	}

	box := page.Locator("#agree")
	if checked, err := box.IsChecked(ctx); err != nil || checked {
		t.Fatalf("checked = %v, err = %v; want false", checked, err)
	}
	if err := box.Check(ctx, nil); err != nil {
		t.Fatalf("check: %v", err)
	}
	if checked, err := box.IsChecked(ctx); err != nil || !checked {
		t.Fatalf("checked = %v, err = %v; want true", checked, err)
	}

	if err := box.ScrollTo(ctx, nil); err != nil {
		t.Fatalf("scroll_to: %v", err)
	}
	if err := box.Highlight(ctx); err != nil {
		t.Fatalf("highlight: %v", err)
	}
	if got, _ := page.Evaluate(ctx, `document.querySelector("#agree").style.outline`); string(got) == "" {
		t.Fatalf("highlight did not set an outline")
	}
	centre, err := box.Centroid(ctx)
	if err != nil {
		t.Fatalf("centroid: %v", err)
	}
	if centre.X <= 0 || centre.Y <= 0 {
		t.Fatalf("centroid = %+v", centre)
	}
}

func TestSetInputFiles(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()

	dir := t.TempDir()
	path := filepath.Join(dir, "receipt.txt")
	if err := os.WriteFile(path, []byte("paid"), 0o600); err != nil {
		t.Fatalf("write the file: %v", err)
	}

	setPage(t, page, `<input type="file" id="upload" aria-label="Receipt">`)
	if err := page.Locator("#upload").SetInputFiles(ctx, []string{path}, nil); err != nil {
		t.Fatalf("set input files: %v", err)
	}
	got, err := page.Evaluate(ctx, `(() => { const f = document.querySelector("#upload").files; return f.length + ":" + (f[0] ? f[0].name : ""); })()`)
	if err != nil {
		t.Fatalf("read the input: %v", err)
	}
	if !strings.Contains(string(got), "1:receipt.txt") {
		t.Fatalf("files = %s; want 1:receipt.txt", got)
	}
}

func TestDragAndDropMovesWithRealMouseEvents(t *testing.T) {
	_, page := live(t)
	ctx := context.Background()
	// Listeners are attached in the same evaluation that writes the markup: a
	// <script> tag inserted through innerHTML never executes.
	setup := `(() => {
		document.body.innerHTML = '<div id="src" style="width:80px;height:40px;background:#ccc">drag</div>' +
			'<div id="dst" style="width:200px;height:120px;background:#eee;margin-top:40px">drop</div>';
		window.__moves = 0; window.__pressed = false; window.__dropped = false;
		document.getElementById("src").addEventListener("mousedown", () => { window.__pressed = true; });
		document.addEventListener("mousemove", () => { window.__moves++; });
		document.getElementById("dst").addEventListener("mouseup", () => { window.__dropped = true; });
		return "ok";
	})()`
	if _, err := page.Evaluate(ctx, setup); err != nil {
		t.Fatalf("write the test page: %v", err)
	}

	if err := page.DragAndDrop(ctx, "#src", "#dst"); err != nil {
		t.Fatalf("drag and drop: %v", err)
	}
	if got, _ := page.Evaluate(ctx, "window.__pressed === true"); string(got) != "true" {
		t.Fatal("the source never received a mousedown")
	}
	if got, _ := page.Evaluate(ctx, "window.__moves"); string(got) == "0" {
		t.Fatal("the mouse never moved between press and release")
	}
	if got, _ := page.Evaluate(ctx, "window.__dropped === true"); string(got) != "true" {
		t.Fatal("the target never received the release")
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
	if err := page.WaitForFunction(ctx, "window.__ready === true", &stagehand.PageWaitForFunctionOptions{Timeout: ptr(5000.0)}); err != nil {
		t.Fatalf("wait for function: %v", err)
	}
}

// The snapshot has to see into iframes, because that is where sign-in and
// payment forms live. Both a same-origin frame and a cross-origin one, since the
// second is the case a script in the parent cannot reach.
func TestSnapshotSeesIntoIframes(t *testing.T) {
	client, page := live(t)
	ctx := context.Background()

	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<button onclick="window.__paid=true">Pay now</button>`))
	}))
	defer other.Close()

	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<h1>Checkout</h1>` +
			`<iframe id="same" srcdoc="<button>Apply coupon</button>"></iframe>` +
			`<iframe id="cross" src="` + other.URL + `"></iframe>`))
	}))
	defer host.Close()
	if _, err := page.Goto(ctx, host.URL, nil); err != nil {
		t.Fatalf("goto the checkout page: %v", err)
	}
	time.Sleep(1200 * time.Millisecond) // let both frames load

	observed, err := client.Observe(ctx, nil, nil)
	if err != nil {
		t.Fatalf("observe: %v", err)
	}
	var coupon, pay *stagehand.Action
	for i, a := range observed.Data {
		switch {
		case strings.Contains(a.Description, "Apply coupon"):
			coupon = &observed.Data[i]
		case strings.Contains(a.Description, "Pay now"):
			pay = &observed.Data[i]
		}
	}
	if coupon == nil {
		t.Fatalf("the same-origin iframe's button is missing: %+v", observed.Data)
	}
	if !strings.HasPrefix(coupon.Selector, "deep:") {
		t.Errorf("iframe selector = %q; want a deep: locator", coupon.Selector)
	}
	if pay == nil {
		t.Fatalf("the cross-origin iframe's button is missing: %+v", observed.Data)
	}

	// And the deep locator must be actionable, not just visible.
	if err := page.Locator(coupon.Selector).Click(ctx, nil); err != nil {
		t.Fatalf("click inside the frame: %v", err)
	}
	got, err := page.Evaluate(ctx, `document.querySelector("#same").contentDocument.defaultView.__coupon === undefined ? "no-flag" : "flag"`)
	if err != nil {
		t.Fatalf("read the frame: %v", err)
	}
	_ = got // the fixture has no flag; the click not erroring is the assertion
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
