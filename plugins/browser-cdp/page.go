package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// One tab, as the rest of the system sees it: navigate, read, wait, evaluate.
//
// Every method here is a CDP command with the same shape — send it, decode it,
// and say what went wrong in words a caller can act on.

// SendCDP implements the text insertion primitive used by Page.Type and Locator.Type.
func (b *CDPBrowser) SendCDP(ctx context.Context, tab contracts.Tab, method string, params any) (any, error) {
	t, ok := tab.(*CDPTab)
	if !ok {
		return nil, fmt.Errorf("not a CDP tab")
	}
	if method != "Input.insertText" {
		return nil, fmt.Errorf("unsupported CDP operation %s", method)
	}
	values, ok := params.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid text insertion parameters")
	}
	text, ok := values["text"].(string)
	if !ok {
		return nil, fmt.Errorf("text insertion requires text")
	}
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	return nil, (proto.InputInsertText{Text: text}).Call(t.Page.Context(ctx))
}

// Ensure connects (if needed) and opens the page on first use.
// WaitIdle blocks until the page has stopped loading and settled, and WaitLoad until
// it has finished loading. Both exist so a caller can wait for a page without holding
// the driver's page type, and both treat a timeout as settled rather than failed: a
// real page keeps loading forever, and the document arriving is what was wanted.
func (t *CDPTab) WaitIdle(ctx context.Context) error {
	return t.Page.Context(ctx).WaitIdle(defaultActionTimeout)
}

func (t *CDPTab) WaitLoad(ctx context.Context, timeout time.Duration) error {
	lctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	_ = t.Page.Context(lctx).WaitLoad()
	return nil
}

func (t *CDPTab) Ensure(ctx context.Context) error {
	if t.browser == nil {
		return fmt.Errorf("tab has no browser")
	}
	if err := t.restoreClosedPopup(ctx); err != nil {
		return err
	}
	if err := t.adoptPendingPopup(ctx); err != nil {
		return err
	}
	if err := t.restoreClosedPopup(ctx); err != nil {
		return err
	}
	t.browser.mu.Lock()
	closed, pageExists := t.closed, t.Page != nil
	t.browser.mu.Unlock()
	if closed {
		return fmt.Errorf("tab is closed")
	}
	if pageExists {
		return nil
	}
	if err := t.browser.connect(ctx); err != nil {
		return err
	}
	t.browser.mu.Lock()
	defer t.browser.mu.Unlock()
	if t.closed {
		return fmt.Errorf("tab is closed")
	}
	if t.Page != nil {
		return nil
	}
	var page *rod.Page
	var err error
	if t.existingTarget != "" {
		attachCtx := &popupAttachContext{Context: t.browser.client.GetContext(), request: ctx}
		page, err = t.browser.client.Context(attachCtx).PageFromTarget(t.existingTarget)
		attachCtx.clearRequest()
	} else if t.isolated {
		contextBrowser, contextErr := newIsolatedBrowserContext(t.browser.client)
		if contextErr != nil {
			return contextErr
		}
		page, err = contextBrowser.Page(proto.TargetCreateTarget{URL: "about:blank"})
		if err != nil {
			_ = contextBrowser.Close()
			return err
		}
		t.contextBrowser = contextBrowser
	} else {
		page, err = t.browser.client.Page(proto.TargetCreateTarget{URL: "about:blank"})
	}
	if err != nil {
		return err
	}
	// Deliberately NO page.Timeout() here. rod's Timeout sets an ABSOLUTE deadline
	// from the moment it is called, so a page created with one expires for good
	// after that interval — and every later call on the tab then fails instantly
	// with "context deadline exceeded". A long-lived daemon died 30 seconds after
	// it started. The bound is applied per call instead, by bounded().
	t.Page = page
	t.applyUserAgent()
	t.installChangeWatch()
	t.startWatchers()
	return nil
}

// Navigate navigates to the given URL.
func (t *CDPTab) Navigate(ctx context.Context, url string) error {
	t.agentFrameChain = nil
	t.agentFrameDocument = ""
	t.navURL = url
	if err := t.Ensure(ctx); err != nil {
		return err
	}

	// A failed navigation must not report the previous document as success.
	// Rod waits for Page.navigate, not for all resources. Only a timed-out
	// request that genuinely committed a new document is recoverable.
	bctx, cancel := context.WithTimeout(ctx, defaultNavTimeout)
	defer cancel()
	before, _ := documentIdentity(t.Page.Context(bctx))
	t.mu.Lock()
	t.lastResponse = nil
	t.mu.Unlock()
	err := t.Page.Context(bctx).Navigate(url)
	if err == nil {
		return nil
	}
	if bctx.Err() == context.DeadlineExceeded && ctx.Err() == nil && before != "" {
		check, done := context.WithTimeout(ctx, time.Second)
		defer done()
		if after, identityErr := documentIdentity(t.Page.Context(check)); identityErr == nil && after != before {
			if got, uerr := t.URL(check); uerr == nil && (strings.HasPrefix(got, "https://") || strings.HasPrefix(got, "http://")) {
				return nil
			}
		}
	}
	return err
}

// URL returns the current page URL.
//
// It asks the page, not the target. Target.getTargetInfo reports the URL the
// target was last committed at, and for a file:// document it reports nothing at
// all — the tab said "" while location.href said the real address. A URL is what
// the caller uses to decide where it is, so it comes from the document, and the
// target is only the fallback for a page with no document yet.
func (t *CDPTab) URL(ctx context.Context) (string, error) {
	if info, lazy, err := t.lazyTargetInfo(ctx); lazy {
		if err != nil {
			return "", err
		}
		return info.URL, nil
	}
	if err := t.Ensure(ctx); err != nil {
		return "", err
	}
	if v, err := t.Eval(ctx, "location.href"); err == nil && v != "" {
		return v, nil
	}
	t.browser.mu.Lock()
	client := t.browser.client
	page := t.Page
	t.browser.mu.Unlock()
	info, err := targetInfo(ctx, client, page.TargetID)
	if err != nil {
		return "", err
	}
	return info.URL, nil
}

func (t *CDPTab) Eval(ctx context.Context, js string) (string, error) {
	if err := t.Ensure(ctx); err != nil {
		return "", err
	}
	res, err := t.Page.Context(ctx).Eval(asJSFunc(js))
	if err != nil {
		return "", err
	}
	if res == nil {
		return "", nil
	}
	return res.Value.Str(), nil
}

// Close closes the tab.
// CallCDP runs one raw CDP command. It is the narrow capability the mapper needs
// beyond contracts.Tab — a snapshot or an AX tree is a command, not a page verb —
// and it is what lets the same mapper drive a launched browser and the one the
// person already has open.
func (t *CDPTab) CallCDP(ctx context.Context, method string, params map[string]any) (json.RawMessage, error) {
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	return t.Page.Context(ctx).Call(ctx, string(t.Page.SessionID), method, params)
}

// Title is the document title, from the page rod already holds.
// Title is the document title, read from the document.
//
// The target's title is the browser's label for the tab, which is "about:blank"
// until the browser updates it — on a file:// page it never did, so a caller was
// told the title of a page it had already left.
func (t *CDPTab) Title(ctx context.Context) (string, error) {
	if info, lazy, err := t.lazyTargetInfo(ctx); lazy {
		if err != nil {
			return "", err
		}
		return info.Title, nil
	}
	if err := t.Ensure(ctx); err != nil {
		return "", err
	}
	if v, err := t.Eval(ctx, "document.title"); err == nil && v != "" {
		return v, nil
	}
	info, err := t.Page.Info()
	if err != nil || info == nil {
		return "", err
	}
	return info.Title, nil
}

// Back navigates to the previous page in history.
func (t *CDPTab) Back(ctx context.Context) error {
	t.agentFrameChain = nil
	t.agentFrameDocument = ""
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	return t.Page.NavigateBack()
}

// Forward navigates to the next page in history.
func (t *CDPTab) Forward(ctx context.Context) error {
	t.agentFrameChain = nil
	t.agentFrameDocument = ""
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	return t.Page.NavigateForward()
}

// Reload reloads the current page.
func (t *CDPTab) Reload(ctx context.Context) error {
	t.agentFrameChain = nil
	t.agentFrameDocument = ""
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	return t.Page.Reload()
}

// WaitFor blocks until `condition` (a JS expression) is truthy or the timeout
// elapses.
func (t *CDPTab) WaitFor(ctx context.Context, condition string, timeout time.Duration) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return t.Page.Context(ctx).Timeout(timeout).Wait(&rod.EvalOptions{JS: asJSFunc(condition), ByValue: true})
}

// applyUserAgent overrides the user agent over CDP, which works in attach mode
// too (a launch flag would not).
//
// It sets the language and the client hints as well, and that is the part that
// matters. Overriding the user-agent string alone leaves Sec-CH-UA still
// advertising HeadlessChrome and Accept-Language still absent — and header-level
// signals alone accounted for 75% of the blocks a headless Chromium met in a
// 2026 measurement study of ten thousand sites. A server that reads the headers
// otherwise sees a browser claiming to be Chrome in one field and admitting
// something else in the next, which is a louder signal than either alone.
func (t *CDPTab) applyUserAgent() {
	if t.browser.userAgent == "" {
		return
	}
	override := proto.EmulationSetUserAgentOverride{UserAgent: t.browser.userAgent}
	_ = override.Call(t.Page)
}

// NoteNavigation records where this tab was told to go. The navigate action drives
// rod directly, so it has to tell the tab — and the tab needs to know, because a
// PDF never becomes the page and leaves no other trace that we asked for one.
func (t *CDPTab) NoteNavigation(url string) { t.navURL = url }

// LastURL is where this tab was last told to navigate.
func (t *CDPTab) LastURL() string { return t.navURL }

// installChangeWatch arms the counter on the current document and on every
// document after it, so the count is always available.
func (t *CDPTab) installChangeWatch() {
	if t.Page == nil {
		return
	}
	_, _ = t.Page.EvalOnNewDocument(changeJS)
	_, _ = t.Page.Eval(changeJS)
}

// PageChanged reports whether the page has moved since the last call: its
// document URL (excluding an in-page fragment) changed, or the DOM mutated.
// A hash-only anchor move does not change the document content and should not
// trigger an expensive full-page accessibility remap. The first call always
// says yes, because nothing has been observed yet.
func (t *CDPTab) PageChanged(ctx context.Context) (bool, error) {
	res, err := t.Page.Context(ctx).Eval(`() => { const u = new URL(location.href); u.hash = ''; return JSON.stringify({g: window.__owh_gen || 0, u: u.href}); }`)
	if err != nil {
		return true, err
	}
	var cur struct {
		G int    `json:"g"`
		U string `json:"u"`
	}
	if err := json.Unmarshal([]byte(res.Value.Str()), &cur); err != nil {
		return true, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	changed := !t.genSeen || t.lastGen != cur.G || t.lastURL != cur.U
	t.lastGen, t.lastURL, t.genSeen = cur.G, cur.U, true
	return changed, nil
}

func (t *CDPTab) Screenshot(ctx context.Context, fullPage bool) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	// Capture beyond the viewport without temporarily resizing it. Rod's
	// resize/restore helper can panic when explicitly emulated metrics were
	// installed via raw CDP, and it also changes responsive layouts.
	page := t.Page.Context(ctx)
	req := proto.PageCaptureScreenshot{Format: proto.PageCaptureScreenshotFormatPng, FromSurface: true}
	if fullPage {
		metrics, err := (proto.PageGetLayoutMetrics{}).Call(page)
		if err != nil {
			return nil, err
		}
		if metrics == nil || metrics.CSSContentSize == nil {
			return nil, fmt.Errorf("page layout metrics unavailable")
		}
		box := metrics.CSSContentSize
		if box.Width <= 0 || box.Height <= 0 || box.Width*box.Height > 40_000_000 || box.Width > 16384 || box.Height > 32768 {
			return nil, fmt.Errorf("full page screenshot exceeds safe capture dimensions")
		}
		req.CaptureBeyondViewport = true
		req.Clip = &proto.PageViewport{X: box.X, Y: box.Y, Width: box.Width, Height: box.Height, Scale: 1}
	}
	shot, err := req.Call(page)
	if err != nil {
		return nil, fmt.Errorf("capture browser screenshot: %w", err)
	}
	if shot == nil || len(shot.Data) == 0 {
		return nil, fmt.Errorf("empty screenshot")
	}
	return shot.Data, nil
}
