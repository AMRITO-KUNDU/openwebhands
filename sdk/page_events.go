package openwebhands

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"openwebhands/contracts"
)

// The locators a person would use, and the live feed of what the page is doing.
//
// "Click Sign in" is how a human describes a target: by the words on it, not by
// its XPath. GetByText matches the smallest element whose words are those words;
// GetByRole matches the accessible role and name the browser computed, which is
// what a screen reader would announce.

// GetByRoleOptions configures GetByRole.
type GetByRoleOptions struct {
	// Name is the accessible name to match. Omit to match by role alone.
	Name string `json:"name,omitempty"`
	// Exact requires the whole name, case-sensitively. Default is a case-insensitive
	// substring match.
	Exact bool `json:"exact,omitempty"`
	// Nth picks the nth match, 1-based. Zero is the first.
	Nth int `json:"nth,omitempty"`

	// The states below are read from the browser's accessibility tree. An absent
	// state does not match false — a control that never reports "checked" is not a
	// checked control — except Disabled, where an absent value means enabled.
	Checked  *bool `json:"checked,omitempty"`
	Pressed  *bool `json:"pressed,omitempty"`
	Selected *bool `json:"selected,omitempty"`
	Expanded *bool `json:"expanded,omitempty"`
	Disabled *bool `json:"disabled,omitempty"`
	// Level matches a heading's level, or a listitem's, row's or treeitem's.
	Level *int `json:"level,omitempty"`
}

// GetByTextOptions configures GetByText.
type GetByTextOptions struct {
	// Exact requires the whole text, case-sensitively. Default is a
	// case-insensitive substring match.
	Exact bool `json:"exact,omitempty"`
}

// GetByRole returns a locator for the element the browser says has this role and
// name.
//
// The name comes from Chromium's accessibility tree, so a label, an aria-label
// and an element's own contents all count — the same computation a screen reader
// uses, which is why it finds controls that a selector would miss.
func (p *Page) GetByRole(role string, options *GetByRoleOptions) *PageLocator {
	query := contracts.AXQuery{Role: role}
	if options != nil {
		query.Name = options.Name
		query.Exact = options.Exact
		query.Nth = options.Nth
		query.Checked = options.Checked
		query.Pressed = options.Pressed
		query.Selected = options.Selected
		query.Expanded = options.Expanded
		query.Disabled = options.Disabled
		query.Level = options.Level
	}
	return p.Locator(contracts.EncodeAXQuery(query))
}

// GetByText returns a locator for the smallest element whose text matches.
//
// Smallest matters: the div that wraps the form also contains the words, and
// clicking it is not what anyone meant.
func (p *Page) GetByText(text string, options *GetByTextOptions) *PageLocator {
	exact := options != nil && options.Exact
	return p.Locator(contracts.EncodeText(contracts.TextQuery{Text: text, Exact: exact}))
}

// ConsoleEvent is one console message.
type ConsoleEvent struct {
	Level string    `json:"level"`
	Text  string    `json:"text"`
	Time  time.Time `json:"time"`
}

// CDPSubscription is a live subscription. Unsubscribe stops it; calling it twice
// is safe and does nothing the second time.
type CDPSubscription struct {
	once        sync.Once
	unsubscribe func()
}

// Unsubscribe stops delivery.
func (s *CDPSubscription) Unsubscribe() {
	if s == nil || s.unsubscribe == nil {
		return
	}
	s.once.Do(s.unsubscribe)
}

// OnConsole subscribes to console messages from this page.
//
// The listener runs on the driver's event goroutine: collect what it gives you and
// act on it afterwards. Calling back into the page from inside a listener will
// block the feed.
func (p *Page) OnConsole(ctx context.Context, listener func(ConsoleEvent)) (*CDPSubscription, error) {
	if listener == nil {
		return nil, errors.New("on console: a listener is required")
	}
	sub, ok := p.tab.(contracts.ConsoleSubscriber)
	if !ok {
		return nil, errors.New("on console: this driver does not push console messages")
	}
	return &CDPSubscription{unsubscribe: sub.SubscribeConsole(func(m contracts.ConsoleMessage) {
		listener(ConsoleEvent{Level: m.Level, Text: m.Text, Time: m.Time})
	})}, nil
}

// OnResponse subscribes to network responses from this page and its frames, from
// now on. Bodies are read from the browser while the page is still open.
//
// The listener runs on the driver's event goroutine; see OnConsole.
func (p *Page) OnResponse(ctx context.Context, listener func(*Response)) (*CDPSubscription, error) {
	if listener == nil {
		return nil, errors.New("on response: a listener is required")
	}
	sub, ok := p.tab.(contracts.ResponseSubscriber)
	if !ok {
		return nil, errors.New("on response: this driver does not push network responses")
	}
	return &CDPSubscription{unsubscribe: sub.SubscribeResponses(func(info contracts.ResponseInfo) {
		if resp := newResponse(p.tab, info, true); resp != nil {
			listener(resp)
		}
	})}, nil
}

// On subscribes by event name. "console" is the supported event; it is the same
// as OnConsole, which is the name to prefer.
func (p *Page) On(ctx context.Context, event string, listener func(ConsoleEvent)) (*CDPSubscription, error) {
	switch event {
	case "console":
		return p.OnConsole(ctx, listener)
	}
	return nil, fmt.Errorf("unsupported event %q (only \"console\")", event)
}
