package stagehand

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"openwebhands/contracts"
)

// Page is one tab, in Playwright's shape: navigation, evaluation, screenshots,
// and Locator for everything that acts on an element.
type Page struct {
	browser *Browser
	tab     contracts.Tab

	mu        sync.RWMutex
	lastTitle string
	lastURL   string
}

// PageID is the tab's identifier.
func (p *Page) PageID() string { return p.tab.ID() }

// Goto navigates and returns the main-document response, or nil when the page
// reported none.
func (p *Page) Goto(ctx context.Context, url string, options *PageNavigationOptions) (*Response, error) {
	// The policy is checked before the request leaves, which is the only moment a
	// blocked domain can be stopped rather than reported.
	if err := p.browser.checkDomain(url); err != nil {
		return nil, fmt.Errorf("goto %s: %w", url, err)
	}
	if err := p.tab.Navigate(ctx, url); err != nil {
		return nil, fmt.Errorf("goto %s: %w", url, err)
	}
	p.waitLoad(ctx, options)
	if err := p.enforcePolicyAfterNavigation(ctx); err != nil {
		return nil, err
	}
	return p.navigationResponse(ctx)
}

// Reload reloads the document.
func (p *Page) Reload(ctx context.Context, options *PageReloadOptions) (*Response, error) {
	if err := p.tab.Reload(ctx); err != nil {
		return nil, fmt.Errorf("reload: %w", err)
	}
	p.waitLoad(ctx, &PageNavigationOptions{Timeout: optionsTimeout(options)})
	if err := p.enforcePolicyAfterNavigation(ctx); err != nil {
		return nil, err
	}
	return p.navigationResponse(ctx)
}

// GoBack goes one entry back in history.
func (p *Page) GoBack(ctx context.Context, options *PageNavigationOptions) (*Response, error) {
	if err := p.tab.Back(ctx); err != nil {
		return nil, fmt.Errorf("go back: %w", err)
	}
	p.waitLoad(ctx, options)
	if err := p.enforcePolicyAfterNavigation(ctx); err != nil {
		return nil, err
	}
	return p.navigationResponse(ctx)
}

// GoForward goes one entry forward in history.
func (p *Page) GoForward(ctx context.Context, options *PageNavigationOptions) (*Response, error) {
	if err := p.tab.Forward(ctx); err != nil {
		return nil, fmt.Errorf("go forward: %w", err)
	}
	p.waitLoad(ctx, options)
	if err := p.enforcePolicyAfterNavigation(ctx); err != nil {
		return nil, err
	}
	return p.navigationResponse(ctx)
}

func optionsTimeout(o *PageReloadOptions) *int {
	if o == nil {
		return nil
	}
	return o.Timeout
}

// waitLoad waits for the load state the caller asked for, defaulting to load.
func (p *Page) waitLoad(ctx context.Context, options *PageNavigationOptions) {
	state := LoadStateLoad
	timeout := 30 * time.Second
	if options != nil {
		if options.WaitUntil != nil {
			state = *options.WaitUntil
		}
		if options.Timeout != nil && *options.Timeout > 0 {
			timeout = time.Duration(*options.Timeout) * time.Millisecond
		}
	}
	_ = p.WaitForLoadState(ctx, state, &PageWaitForLoadStateOptions{Timeout: optionsInt(timeout)})
}

func optionsInt(d time.Duration) *int {
	ms := int(d / time.Millisecond)
	return &ms
}

// navigationResponse is the main-document response of the navigation just
// performed, or nil when the driver saw none (a data: URL, a page from cache).
func (p *Page) navigationResponse(ctx context.Context) (*Response, error) {
	info, ok := p.tab.DocumentResponse(ctx)
	return newResponse(p.tab, info, ok), nil
}

// URL is the current address.
func (p *Page) URL(ctx context.Context) (string, error) {
	u, err := p.tab.URL(ctx)
	if err == nil && u != "" {
		p.mu.Lock()
		p.lastURL = u
		p.mu.Unlock()
	}
	return u, err
}

// Title is the document title.
func (p *Page) Title(ctx context.Context) (string, error) {
	title, err := p.tab.Title(ctx)
	if err == nil && title != "" {
		p.mu.Lock()
		p.lastTitle = title
		p.mu.Unlock()
	}
	return title, err
}

// elements is the page as data: the actions it offers, the tree it prints, and
// the text it shows. It is the engine behind Snapshot and Observe, not a second
// way to look at a page.
func (p *Page) elements(ctx context.Context) (Snapshot, error) {
	return p.browser.snapshot.Snapshot(ctx, p.tab, contracts.SnapshotOptions{})
}

// Locator returns a deterministic handle on one element, matched by CSS selector
// or absolute XPath.
func (p *Page) Locator(selector string) *PageLocator {
	return &PageLocator{page: p, selector: selector}
}

// Click is the shorthand for Locator(selector).Click.
func (p *Page) Click(ctx context.Context, selector string, options *LocatorClickOptions) error {
	return p.Locator(selector).Click(ctx, options)
}

// Hover is the shorthand for Locator(selector).Hover.
func (p *Page) Hover(ctx context.Context, selector string, options *LocatorClickOptions) error {
	return p.Locator(selector).Hover(ctx, options)
}

// Type inserts text at the caret of whatever has focus.
func (p *Page) Type(ctx context.Context, value string, options *PageTypeOptions) error {
	if _, err := p.browser.inner.SendCDP(ctx, p.tab, "Input.insertText", map[string]any{"text": value}); err != nil {
		return fmt.Errorf("type: %w", err)
	}
	return nil
}

// PageTypeOptions configures Page.Type.
type PageTypeOptions struct {
	Delay *float64 `json:"delay,omitempty"`
}

// PageKeyPressOptions configures Page.KeyPress.
type PageKeyPressOptions struct {
	Delay *float64 `json:"delay,omitempty"`
}

// KeyPress sends one key or chord, such as "Enter" or "Control+A".
func (p *Page) KeyPress(ctx context.Context, key string, options *PageKeyPressOptions) error {
	if err := p.tab.Keys(ctx, key); err != nil {
		return fmt.Errorf("press %s: %w", key, err)
	}
	return nil
}

// Evaluate runs a JavaScript expression and returns its value as JSON.
func (p *Page) Evaluate(ctx context.Context, expression string) (json.RawMessage, error) {
	out, err := p.tab.Eval(ctx, expression)
	if err != nil {
		return nil, fmt.Errorf("evaluate: %w", err)
	}
	if json.Valid([]byte(out)) {
		return json.RawMessage(out), nil
	}
	encoded, err := json.Marshal(out)
	if err != nil {
		return nil, fmt.Errorf("evaluate: encode result: %w", err)
	}
	return json.RawMessage(encoded), nil
}

// Screenshot captures the page as PNG.
func (p *Page) Screenshot(ctx context.Context, options *ScreenshotOptions) ([]byte, error) {
	full := options != nil && options.FullPage != nil && *options.FullPage
	return p.tab.Screenshot(ctx, full)
}

// WaitForSelector blocks until the selector resolves.
func (p *Page) WaitForSelector(ctx context.Context, selector string, options *PageWaitForSelectorOptions) error {
	timeout := 30 * time.Second
	if options != nil && options.Timeout != nil && *options.Timeout > 0 {
		timeout = time.Duration(*options.Timeout) * time.Millisecond
	}
	state := "attached"
	if options != nil && options.State != nil {
		state = *options.State
	}
	cond := selectorExistsJS(selector)
	if state == "hidden" || state == "detached" {
		cond = "!(" + cond + ")"
	}
	if err := p.tab.WaitFor(ctx, cond, timeout); err != nil {
		return fmt.Errorf("wait for %s: %w", selector, err)
	}
	return nil
}

// WaitForLoadState blocks until the document reaches a load state.
func (p *Page) WaitForLoadState(ctx context.Context, state LoadState, options *PageWaitForLoadStateOptions) error {
	timeout := 30 * time.Second
	if options != nil && options.Timeout != nil && *options.Timeout > 0 {
		timeout = time.Duration(*options.Timeout) * time.Millisecond
	}
	cond := "document.readyState === 'complete'"
	switch state {
	case LoadStateDOMContentLoaded:
		cond = "document.readyState !== 'loading'"
	case LoadStateNetworkIdle:
		cond = "document.readyState === 'complete'"
	}
	if err := p.tab.WaitFor(ctx, cond, timeout); err != nil {
		return fmt.Errorf("wait for %s: %w", state, err)
	}
	return nil
}

// WaitForTimeout sleeps, for the cases where a page offers no better signal.
func (p *Page) WaitForTimeout(ctx context.Context, ms int) error {
	if ms <= 0 {
		return nil
	}
	timer := time.NewTimer(time.Duration(ms) * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// Close closes this page.
func (p *Page) Close(ctx context.Context) error {
	if err := p.browser.inner.CloseTab(ctx, p.tab.ID()); err != nil {
		return fmt.Errorf("close page: %w", err)
	}
	p.browser.mu.Lock()
	delete(p.browser.pages, p.tab.ID())
	if p.browser.active == p {
		p.browser.active = nil
	}
	p.browser.mu.Unlock()
	return nil
}

// selectorExistsJS is a JavaScript condition that is true when the selector
// resolves. XPath starts with "/", everything else is a CSS selector — the same
// rule the driver uses.
func selectorExistsJS(selector string) string {
	q, _ := json.Marshal(selector)
	if strings.HasPrefix(selector, "/") {
		return fmt.Sprintf(`!!document.evaluate(%s, document, null, XPathResult.FIRST_ORDERED_NODE_TYPE, null).singleNodeValue`, q)
	}
	return fmt.Sprintf(`!!document.querySelector(%s)`, q)
}

// enforcePolicyAfterNavigation catches the case the pre-check cannot: history
// navigation and a server redirect both land on a URL nobody named in advance. A
// blocked page is left rather than reported, because reporting it while it stays
// loaded protects nobody.
func (p *Page) enforcePolicyAfterNavigation(ctx context.Context) error {
	u, err := p.URL(ctx)
	if err != nil || u == "" {
		return nil
	}
	if err := p.browser.checkDomain(u); err != nil {
		_ = p.tab.Navigate(ctx, "about:blank")
		return fmt.Errorf("%w (left the page)", err)
	}
	return nil
}
