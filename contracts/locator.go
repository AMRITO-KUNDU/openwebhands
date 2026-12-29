package contracts

import (
	"context"
	"encoding/json"
	"strings"
)

// Locators that need more than one selector, and accessibility queries that need
// more than a role and a name.
//
// Chaining is how a person narrows: "the button inside the Billing card". A
// filter is how they narrow again: "the card that says Billing". Both are
// resolved at the moment of use, against the live page, so a re-render does not
// leave the locator pointing at yesterday's DOM.

// ChainPrefix marks a locator built from steps.
const ChainPrefix = "chain:"

// ChainStep is one hop: a CSS selector or an XPath, resolved inside the matches
// of the step before it.
type ChainStep struct {
	Selector string `json:"selector"`
	// HasText keeps only the matches whose text contains this, case-insensitively.
	// It belongs to the step it was set on: filtering a card and then asking for
	// the button inside it means "the button in the matching card", not "the
	// button whose own text matches".
	HasText string `json:"hasText,omitempty"`
	// HasNotText keeps only the matches whose text does not contain this.
	HasNotText string `json:"hasNotText,omitempty"`
}

// ChainQuery is a stepped locator with an optional text filter and index.
type ChainQuery struct {
	Steps []ChainStep `json:"steps"`
	// Nth picks one match, zero-based, after every step and filter. Zero is the first.
	Nth int `json:"nth,omitempty"`
}

// EncodeChain renders a stepped locator as an identifier.
func EncodeChain(q ChainQuery) string {
	b, _ := json.Marshal(q)
	return ChainPrefix + string(b)
}

// DecodeChain parses a stepped locator, reporting whether the identifier is one.
func DecodeChain(identifier string) (ChainQuery, bool) {
	if !strings.HasPrefix(identifier, ChainPrefix) {
		return ChainQuery{}, false
	}
	var q ChainQuery
	if err := json.Unmarshal([]byte(strings.TrimPrefix(identifier, ChainPrefix)), &q); err != nil {
		return ChainQuery{}, false
	}
	if len(q.Steps) == 0 {
		return ChainQuery{}, false
	}
	return q, true
}

// AXQueryPrefix marks an accessibility query with more than a role and a name.
const AXQueryPrefix = "axq:"

// AXQuery matches an element by the role and name the browser computed, and by
// the state it reports.
//
// An absent state does not match false — a control that never reports "checked"
// is not a checked control — except for Disabled, where an absent value means
// enabled.
type AXQuery struct {
	Role  string `json:"role"`
	Name  string `json:"name,omitempty"`
	Exact bool   `json:"exact,omitempty"`
	Nth   int    `json:"nth,omitempty"`

	Checked  *bool `json:"checked,omitempty"`
	Pressed  *bool `json:"pressed,omitempty"`
	Selected *bool `json:"selected,omitempty"`
	Expanded *bool `json:"expanded,omitempty"`
	Disabled *bool `json:"disabled,omitempty"`
	Level    *int  `json:"level,omitempty"`
}

// EncodeAXQuery renders an accessibility query as an identifier.
func EncodeAXQuery(q AXQuery) string {
	b, _ := json.Marshal(q)
	return AXQueryPrefix + string(b)
}

// DecodeAXQuery parses an accessibility query, reporting whether the identifier
// is one.
func DecodeAXQuery(identifier string) (AXQuery, bool) {
	if !strings.HasPrefix(identifier, AXQueryPrefix) {
		return AXQuery{}, false
	}
	var q AXQuery
	if err := json.Unmarshal([]byte(strings.TrimPrefix(identifier, AXQueryPrefix)), &q); err != nil {
		return AXQuery{}, false
	}
	return q, true
}

// AgentRefPrefix denotes live browser-node references used by agent transports.
const AgentRefPrefix = "node:"

// BoundRefPrefix identifies an element resolved exactly once from a selector.
const BoundRefPrefix = "bound:"

// IsPlainSelector reports whether an identifier is a CSS selector or an XPath —
// something a page script can resolve on its own. Everything else (a text
// locator, an accessibility query, a stepped locator, a frame path) has to be
// collapsed first.
func IsPlainSelector(identifier string) bool {
	for _, prefix := range []string{TextPrefix, AXQueryPrefix, ChainPrefix, DeepPrefix, AgentRefPrefix, BoundRefPrefix, "ax:"} {
		if strings.HasPrefix(identifier, prefix) {
			return false
		}
	}
	return true
}

// WebMCPProvider is implemented by a driver whose pages can expose tools to
// agents through navigator.modelContext.
type WebMCPProvider interface {
	WebMCPTools(ctx context.Context) ([]WebMCPTool, error)
}

// SelectorResolver turns any locator identifier into a plain CSS selector or
// absolute XPath.
//
// A stepped locator cannot be read by a page script that only knows how to
// resolve one selector, so the reader asks the driver to collapse it first.
type SelectorResolver interface {
	ResolveSelector(ctx context.Context, identifier string) (string, error)
}
