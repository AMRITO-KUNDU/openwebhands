package openwebhands

// Who a browser, a page and a locator are: the accessors a caller reads
// before it does anything else.

type BrowserProvider string

const (
	// BrowserProviderLocal is a browser on this machine.
	BrowserProviderLocal BrowserProvider = "local"
	// BrowserProviderBrowserbase is a cloud browser. This build has none.
	BrowserProviderBrowserbase BrowserProvider = "browserbase"
)

type BrowserOrigin string

const (
	// BrowserOriginLaunched means this process started it.
	BrowserOriginLaunched BrowserOrigin = "launched"
	// BrowserOriginConnected means it was already running and we attached.
	BrowserOriginConnected BrowserOrigin = "connected"
)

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
