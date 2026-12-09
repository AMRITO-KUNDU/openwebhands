package stagehand

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"openwebhands/contracts"
)

// The parts of Stagehand's Go surface that are not a verb: what a browser is,
// what a page is called, and the two capabilities that live on the context —
// the clipboard and the domain policy.
//
// They are small, and their absence is the kind of gap a caller finds in the
// first five minutes of a port.

// BrowserProvider is where the browser runs.
type BrowserProvider string

const (
	// BrowserProviderLocal is a browser on this machine.
	BrowserProviderLocal BrowserProvider = "local"
	// BrowserProviderBrowserbase is a cloud browser. This build has none.
	BrowserProviderBrowserbase BrowserProvider = "browserbase"
)

// BrowserOrigin is how the browser came to exist.
type BrowserOrigin string

const (
	// BrowserOriginLaunched means this process started it.
	BrowserOriginLaunched BrowserOrigin = "launched"
	// BrowserOriginConnected means it was already running and we attached.
	BrowserOriginConnected BrowserOrigin = "connected"
)

// PageRef identifies a page: its id, and the title and URL last seen for it.
type PageRef struct {
	PageID string  `json:"page_id"`
	Title  *string `json:"title,omitempty"`
	URL    *string `json:"url,omitempty"`
}

// LocatorDescriptor describes a locator without resolving it.
type LocatorDescriptor struct {
	PageID   string `json:"page_id"`
	Selector string `json:"selector"`
	Nth      *int   `json:"nth,omitempty"`
}

// DomainPolicy restricts where the browser may go.
//
// Blocked wins over allowed; an empty allowed list means "anywhere that is not
// blocked". A host matches by suffix, so "example.com" permits
// "www.example.com".
type DomainPolicy struct {
	AllowedDomains []string `json:"allowed_domains,omitempty"`
	BlockedDomains []string `json:"blocked_domains,omitempty"`
}

// Provider reports where the browser runs.
func (b *Browser) Provider() BrowserProvider {
	if b == nil {
		return ""
	}
	return BrowserProviderLocal
}

// Origin reports whether this process launched the browser or attached to one.
func (b *Browser) Origin() BrowserOrigin {
	if b == nil {
		return ""
	}
	return BrowserOriginLaunched
}

// SessionID is the cloud session id. A local browser has none, so it is empty.
func (b *Browser) SessionID() string {
	if b == nil {
		return ""
	}
	return ""
}

// Closed reports whether the browser has been closed.
func (b *Browser) Closed() bool {
	if b == nil {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.closed
}

// Ref identifies this page, with the title and URL last seen for it.
func (p *Page) Ref() PageRef {
	ref := PageRef{PageID: p.PageID()}
	p.mu.RLock()
	if p.lastTitle != "" {
		title := p.lastTitle
		ref.Title = &title
	}
	if p.lastURL != "" {
		u := p.lastURL
		ref.URL = &u
	}
	p.mu.RUnlock()
	return ref
}

// Descriptor describes this locator without resolving it.
func (l *PageLocator) Descriptor() LocatorDescriptor {
	descriptor := LocatorDescriptor{
		PageID:   l.page.PageID(),
		Selector: l.identifier(),
	}
	if l.nth > 0 || len(l.steps) > 0 {
		nth := l.nth
		descriptor.Nth = &nth
	}
	return descriptor
}

// ---- domain policy ---------------------------------------------------------

// policyMu guards the policy on the browser, because a context is a view of it.
type policyHolder struct {
	mu     sync.RWMutex
	policy *DomainPolicy
}

// SetDomainPolicy restricts where this browser may navigate.
func (c *BrowserContext) SetDomainPolicy(ctx context.Context, policy *DomainPolicy) error {
	if c == nil || c.browser == nil {
		return errors.New("set domain policy: no browser")
	}
	var copyOf *DomainPolicy
	if policy != nil {
		copied := DomainPolicy{
			AllowedDomains: append([]string(nil), policy.AllowedDomains...),
			BlockedDomains: append([]string(nil), policy.BlockedDomains...),
		}
		copyOf = &copied
	}
	c.browser.policy.mu.Lock()
	c.browser.policy.policy = copyOf
	c.browser.policy.mu.Unlock()
	return nil
}

// GetDomainPolicy returns the policy in force, or nil when there is none.
func (c *BrowserContext) GetDomainPolicy(ctx context.Context) (*DomainPolicy, error) {
	if c == nil || c.browser == nil {
		return nil, errors.New("get domain policy: no browser")
	}
	c.browser.policy.mu.RLock()
	defer c.browser.policy.mu.RUnlock()
	if c.browser.policy.policy == nil {
		return nil, nil
	}
	copied := DomainPolicy{
		AllowedDomains: append([]string(nil), c.browser.policy.policy.AllowedDomains...),
		BlockedDomains: append([]string(nil), c.browser.policy.policy.BlockedDomains...),
	}
	return &copied, nil
}

// Permits reports whether a URL may be visited under this policy.
func (p *DomainPolicy) Permits(rawURL string) error {
	if p == nil {
		return nil
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		// about:blank, data: and file: have no host and are not what a domain
		// policy is about.
		return nil
	}
	host := strings.ToLower(parsed.Hostname())
	for _, blocked := range p.BlockedDomains {
		if hostMatches(host, blocked) {
			return fmt.Errorf("domain policy: %s is blocked", host)
		}
	}
	if len(p.AllowedDomains) == 0 {
		return nil
	}
	for _, allowed := range p.AllowedDomains {
		if hostMatches(host, allowed) {
			return nil
		}
	}
	return fmt.Errorf("domain policy: %s is not in the allowed domains", host)
}

// hostMatches reports whether host is the domain or sits under it.
func hostMatches(host, domain string) bool {
	domain = strings.ToLower(strings.TrimSpace(domain))
	domain = strings.TrimPrefix(domain, ".")
	if domain == "" {
		return false
	}
	return host == domain || strings.HasSuffix(host, "."+domain)
}

// checkDomain applies the policy to a URL before a navigation.
func (b *Browser) checkDomain(rawURL string) error {
	if b == nil {
		return nil
	}
	b.policy.mu.RLock()
	policy := b.policy.policy
	b.policy.mu.RUnlock()
	return policy.Permits(rawURL)
}

// ---- clipboard -------------------------------------------------------------

// BrowserClipboard is the context clipboard.
type BrowserClipboard struct {
	context *BrowserContext
}

// ClipboardOptions scopes a clipboard operation to one page.
type ClipboardOptions struct {
	Page *Page `json:"-"`
}

// ClipboardPasteOptions scopes a paste and picks its shortcut.
type ClipboardPasteOptions struct {
	Page     *Page  `json:"-"`
	Shortcut string `json:"shortcut,omitempty"`
}

// Clipboard returns the context clipboard.
func (c *BrowserContext) Clipboard() *BrowserClipboard {
	return &BrowserClipboard{context: c}
}

// ReadText reads the clipboard.
func (c *BrowserClipboard) ReadText(ctx context.Context, options *ClipboardOptions) (string, error) {
	page, err := c.page(ctx, options)
	if err != nil {
		return "", err
	}
	if granter, ok := page.tab.(interface{ GrantClipboard(context.Context) error }); ok {
		if err := granter.GrantClipboard(ctx); err != nil {
			return "", err
		}
	}
	evaluator, ok := page.tab.(contracts.PromiseEvaluator)
	if !ok {
		return "", errors.New("clipboard read: this driver cannot await a page promise")
	}
	text, err := evaluator.EvalAwait(ctx, `navigator.clipboard.readText()`)
	if err != nil {
		return "", fmt.Errorf("clipboard read: %w (Chrome refuses this on a page it does not consider focused; click into the page first)", err)
	}
	return text, nil
}

// WriteText puts text on the clipboard.
//
// The async clipboard comes first: with the permission granted it does not need a
// user gesture, which a headless page never has. execCommand("copy") is the
// fallback, and it needs the document focused, which is why it is second.
func (c *BrowserClipboard) WriteText(ctx context.Context, text string, options *ClipboardOptions) error {
	page, err := c.page(ctx, options)
	if err != nil {
		return err
	}
	if granter, ok := page.tab.(interface{ GrantClipboard(context.Context) error }); ok {
		_ = granter.GrantClipboard(ctx)
	}
	if evaluator, ok := page.tab.(contracts.PromiseEvaluator); ok {
		if _, err := evaluator.EvalAwait(ctx, fmt.Sprintf(`navigator.clipboard.writeText(%q)`, text)); err == nil {
			return nil
		}
	}

	js := fmt.Sprintf(`(() => {
		const el = document.createElement("textarea");
		el.value = %q;
		el.setAttribute("readonly", "");
		el.style.position = "fixed";
		el.style.opacity = "0";
		document.body.appendChild(el);
		el.select();
		let ok = false;
		try { ok = document.execCommand("copy"); } catch (e) { ok = false; }
		el.remove();
		return ok ? "ok" : "failed";
	})()`, text)
	out, err := page.tab.Eval(ctx, js)
	if err != nil {
		return fmt.Errorf("clipboard write: %w", err)
	}
	if out != "ok" {
		return errors.New("clipboard write: the browser refused the copy")
	}
	return nil
}

// Clear empties the clipboard.
func (c *BrowserClipboard) Clear(ctx context.Context, options *ClipboardOptions) error {
	return c.WriteText(ctx, "", options)
}

// Copy copies the current selection.
func (c *BrowserClipboard) Copy(ctx context.Context, options *ClipboardOptions) error {
	return c.selectionCommand(ctx, "copy", options)
}

// Cut cuts the current selection.
func (c *BrowserClipboard) Cut(ctx context.Context, options *ClipboardOptions) error {
	return c.selectionCommand(ctx, "cut", options)
}

// Paste inserts the clipboard at the caret in the focused element.
//
// Chrome will not accept a synthetic Control+V, so this is the paste a page sees
// when it happens: the clipboard text, inserted at the selection, with the input
// event the framework is listening for. The focused element must be an input, a
// textarea or something contenteditable.
func (c *BrowserClipboard) Paste(ctx context.Context, options *ClipboardPasteOptions) error {
	var target *Page
	if options != nil {
		target = options.Page
	}
	text, err := c.ReadText(ctx, &ClipboardOptions{Page: target})
	if err != nil {
		return err
	}
	page, err := c.page(ctx, &ClipboardOptions{Page: target})
	if err != nil {
		return err
	}
	js := fmt.Sprintf(`(() => {
		const el = document.activeElement;
		if (!el || el === document.body) return "no-focus";
		const text = %q;
		if (typeof el.value === "string") {
			const start = el.selectionStart === null || el.selectionStart === undefined ? el.value.length : el.selectionStart;
			const end = el.selectionEnd === null || el.selectionEnd === undefined ? start : el.selectionEnd;
			el.value = el.value.slice(0, start) + text + el.value.slice(end);
			el.selectionStart = el.selectionEnd = start + text.length;
			el.dispatchEvent(new Event("input", { bubbles: true }));
			return "ok";
		}
		if (el.isContentEditable) {
			const ok = document.execCommand("insertText", false, text);
			return ok ? "ok" : "refused";
		}
		return "no-focus";
	})()`, text)
	out, err := page.tab.Eval(ctx, js)
	if err != nil {
		return fmt.Errorf("clipboard paste: %w", err)
	}
	switch out {
	case "ok":
		return nil
	case "no-focus":
		return errors.New("clipboard paste: focus an input, textarea or editable element first")
	default:
		return errors.New("clipboard paste: the browser refused the insertion")
	}
}

func (c *BrowserClipboard) selectionCommand(ctx context.Context, command string, options *ClipboardOptions) error {
	page, err := c.page(ctx, options)
	if err != nil {
		return err
	}
	js := fmt.Sprintf(`(() => {
		try { return document.execCommand(%q) ? "ok" : "failed"; } catch (e) { return "failed"; }
	})()`, command)
	out, err := page.tab.Eval(ctx, js)
	if err != nil {
		return fmt.Errorf("clipboard %s: %w", command, err)
	}
	if out != "ok" {
		return fmt.Errorf("clipboard %s: nothing was selected, or the browser refused", command)
	}
	return nil
}

func (c *BrowserClipboard) page(ctx context.Context, options *ClipboardOptions) (*Page, error) {
	if c == nil || c.context == nil || c.context.browser == nil {
		return nil, errors.New("clipboard: no browser")
	}
	if options != nil && options.Page != nil {
		return options.Page, nil
	}
	return c.context.browser.activePage(ctx)
}
