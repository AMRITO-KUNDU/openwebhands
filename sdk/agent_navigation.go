package openwebhands

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// followActivation uses the existing driver popup provider. Only targets
// created after an actual successful input, in the same context with the
// verified opener, can be adopted. It is deliberately not a second click.
func (p *Page) followActivation(ctx context.Context, action func() error) error {
	if err := p.tab.Ensure(ctx); err != nil {
		return err
	}
	capture, cancel := context.WithTimeout(ctx, time.Second)
	before := p.tab.PageIDs(capture)
	cancel()
	if err := action(); err != nil {
		return err
	}
	if len(before) > 0 {
		discovery, done := context.WithTimeout(ctx, 6*time.Second)
		defer done()
		_, _ = p.tab.FollowNewPage(discovery, before)
	}
	return nil
}

func activationKey(key string) bool {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "enter", "return", "space", "spacebar":
		return true
	}
	return false
}

// AgentNavigate waits only for initial document readiness. Loaded does not mean
// an agent's intended content is present: inspect AgentPageState and snapshot.
func (p *Page) AgentNavigate(ctx context.Context, address string, timeout *int) (*Response, error) {
	wait := LoadStateDOMContentLoaded
	if timeout == nil {
		timeout = optionsInt(12 * time.Second)
	}
	return p.Goto(ctx, address, &PageNavigationOptions{WaitUntil: &wait, Timeout: timeout})
}

// AgentPageState describes observed document state, not task success. HTTP
// status is omitted when no matching document response is available.
type AgentPageState struct {
	URL           string `json:"-"`
	PageID        string `json:"page_id"`
	ReadyState    string `json:"ready_state,omitempty"`
	HTTPStatus    int    `json:"http_status,omitempty"`
	DocumentState string `json:"document_state"`
	URLChanged    *bool  `json:"url_changed,omitempty"`
	Outcome       string `json:"outcome"`
}

func (p *Page) AgentObservation(ctx context.Context, before string) AgentPageState {
	bctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	s := AgentPageState{PageID: p.PageID(), DocumentState: "unknown", Outcome: "unverified"}
	s.URL, _ = p.URL(bctx)
	s.ReadyState, _ = p.tab.Eval(bctx, "document.readyState")
	switch s.ReadyState {
	case "loading":
		s.DocumentState = "loading"
	case "interactive", "complete":
		s.DocumentState = "document_ready"
	}
	if before != "" && s.URL != "" {
		c := before != s.URL
		s.URLChanged = &c
	}
	if info, ok := p.tab.DocumentResponse(bctx); ok && sameDocumentURL(info.URL, s.URL) {
		s.HTTPStatus = info.Status
		if info.Status >= 400 {
			s.DocumentState = "http_error"
		}
	}
	if strings.HasPrefix(s.URL, "chrome-error:") {
		s.DocumentState = "navigation_error"
	}
	return s
}
func sameDocumentURL(a, b string) bool {
	x, e := url.Parse(a)
	y, f := url.Parse(b)
	if e != nil || f != nil || a == "" || b == "" {
		return false
	}
	x.Fragment = ""
	y.Fragment = ""
	return x.String() == y.String()
}

// AgentTabs is the shared, code-free tab operation used by both transports.
type AgentTabInfo struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Title  string `json:"title"`
	Active bool   `json:"active"`
}

func (c *BrowserContext) AgentTabs(ctx context.Context, op, id, address string) ([]AgentTabInfo, error) {
	if op == "new" {
		p, err := c.NewPage(ctx)
		if err != nil {
			return nil, err
		}
		if address != "" {
			if _, err = p.AgentNavigate(ctx, address, nil); err != nil {
				return nil, err
			}
		}
	} else if op == "select" || op == "close" {
		pages, err := c.Pages(ctx)
		if err != nil {
			return nil, err
		}
		active, err := c.ActivePage(ctx)
		if err != nil {
			return nil, err
		}
		var target *Page
		for i, p := range pages {
			if id == p.PageID() || id == fmt.Sprint(i) || (id == "" && op == "close" && p == active) {
				target = p
				break
			}
		}
		if target == nil {
			return nil, fmt.Errorf("tab not found")
		}
		if op == "select" {
			err = c.SetActivePage(ctx, target)
		} else {
			err = target.Close(ctx)
		}
		if err != nil {
			return nil, err
		}
	} else if op != "" && op != "list" {
		return nil, fmt.Errorf("unknown tab operation")
	}
	pages, err := c.Pages(ctx)
	if err != nil {
		return nil, err
	}
	active, err := c.ActivePage(ctx)
	if err != nil {
		return nil, err
	}
	tabs := make([]AgentTabInfo, 0, len(pages))
	for _, p := range pages {
		u, _ := p.URL(ctx)
		title, _ := p.Title(ctx)
		tabs = append(tabs, AgentTabInfo{p.PageID(), u, title, p.PageID() == active.PageID()})
	}
	return tabs, nil
}
