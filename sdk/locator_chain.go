package openwebhands

import (
	"context"
	"fmt"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// Narrowing a locator: "the button inside the Billing card", "the second one".
//
// Each narrowing returns a new locator; the original is unchanged, and every hop
// is resolved against the live page at the moment of use rather than pinned when
// the locator was built.

// Locator narrows this locator to a descendant, matched by CSS selector or XPath.
func (l *PageLocator) Locator(selector string) *PageLocator {
	steps := append([]contracts.ChainStep{}, l.stepsOrSingle()...)
	steps = append(steps, contracts.ChainStep{Selector: selector})
	return &PageLocator{page: l.page, steps: steps, nth: l.nth}
}

// stepsOrSingle is the chain so far: one selector, or the steps already taken.
func (l *PageLocator) stepsOrSingle() []contracts.ChainStep {
	if len(l.steps) > 0 {
		return l.steps
	}
	return []contracts.ChainStep{{Selector: l.selector}}
}

// Filter keeps the matches whose text satisfies the conditions. Both must pass
// when both are given, and matching is a case-insensitive substring.
func (l *PageLocator) Filter(options *LocatorFilterOptions) *PageLocator {
	next := *l
	next.steps = append([]contracts.ChainStep{}, l.stepsOrSingle()...)
	if options != nil {
		// The filter belongs to the step it was set on: filtering a card and then
		// asking for the button inside it means "the button in the matching card".
		last := len(next.steps) - 1
		next.steps[last].HasText = options.HasText
		next.steps[last].HasNotText = options.HasNotText
	}
	return &next
}

// LocatorFilterOptions configures Filter.
type LocatorFilterOptions struct {
	// HasText keeps elements whose text contains this.
	HasText string `json:"hasText,omitempty"`
	// HasNotText keeps elements whose text does not contain this.
	HasNotText string `json:"hasNotText,omitempty"`
}

// First narrows to the first match.
func (l *PageLocator) First() *PageLocator {
	next := *l
	next.steps = l.stepsOrSingle()
	next.nth = 0
	return &next
}

// Nth narrows to the match at a zero-based index.
func (l *PageLocator) Nth(index int) *PageLocator {
	next := *l
	next.steps = l.stepsOrSingle()
	if index < 0 {
		index = 0
	}
	next.nth = index
	return &next
}

// LocatorSendClickEventOptions configures SendClickEvent.
type LocatorSendClickEventOptions struct {
	// Bubbles lets the event travel up the tree. Default true.
	Bubbles *bool `json:"bubbles,omitempty"`
	// Cancelable lets a handler cancel the event. Default true.
	Cancelable *bool `json:"cancelable,omitempty"`
	// Composed lets the event cross shadow boundaries. Default true.
	Composed *bool `json:"composed,omitempty"`
	// Detail is the event's click count. Default 1.
	Detail *int `json:"detail,omitempty"`
	// Timeout bounds the call, in milliseconds.
	Timeout *float64 `json:"timeout,omitempty"`
}

// SendClickEvent dispatches a DOM click event on the element.
//
// It is the click a page can listen for but a person cannot perform: no pointer
// moves, no hit test, nothing underneath the element has to be visible. That
// makes it useful for a control behind an overlay and wrong for a real button,
// which wants Click.
func (l *PageLocator) SendClickEvent(ctx context.Context, options *LocatorSendClickEventOptions) error {
	sel, err := l.resolved(ctx)
	if err != nil {
		return err
	}
	opts := LocatorSendClickEventOptions{}
	if options != nil {
		opts = *options
	}
	bubbles, cancelable, composed := true, true, true
	if opts.Bubbles != nil {
		bubbles = *opts.Bubbles
	}
	if opts.Cancelable != nil {
		cancelable = *opts.Cancelable
	}
	if opts.Composed != nil {
		composed = *opts.Composed
	}
	detail := 1
	if opts.Detail != nil {
		detail = *opts.Detail
	}

	js := fmt.Sprintf(`(() => {
		const el = %s;
		if (!el) return "missing";
		el.dispatchEvent(new MouseEvent("click", {
			bubbles: %t, cancelable: %t, composed: %t, detail: %d, view: window
		}));
		return "ok";
	})()`, elementJS(sel), bubbles, cancelable, composed, detail)

	out, err := l.page.tab.Eval(ctx, js)
	if err != nil {
		return fmt.Errorf("send click event to %s: %w", l.identifier(), err)
	}
	if out != "ok" {
		return fmt.Errorf("send click event to %s: element not found", l.identifier())
	}
	return nil
}
