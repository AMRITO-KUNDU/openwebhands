package stagehand

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"openwebhands/contracts"
)

// PageLocator is a deterministic handle on one element: a CSS selector or an
// absolute XPath, resolved at the moment of use.
//
// This is the half of the surface that needs no judgement at all, which is why
// Stagehand's README uses it for credentials: observe returns real selectors, and
// the value never has to pass through a model.
type PageLocator struct {
	page     *Page
	selector string

	// A locator that was narrowed — chained, filtered, or indexed — carries its
	// steps instead of one selector, and resolves them together at the moment of
	// use.
	steps []contracts.ChainStep
	nth   int
}

// identifier is what the driver resolves: one selector, or the whole chain.
func (l *PageLocator) identifier() string {
	if len(l.steps) == 0 {
		return l.selector
	}
	return contracts.EncodeChain(contracts.ChainQuery{Steps: l.steps, Nth: l.nth})
}

// resolved collapses a stepped locator into one selector, for the page reads that
// evaluate a selector directly.
func (l *PageLocator) resolved(ctx context.Context) (string, error) {
	if len(l.steps) == 0 && contracts.IsPlainSelector(l.selector) {
		return l.selector, nil
	}
	resolver, ok := l.page.tab.(contracts.SelectorResolver)
	if !ok {
		return "", fmt.Errorf("a stepped locator needs a driver that can collapse it")
	}
	return resolver.ResolveSelector(ctx, l.identifier())
}

// Selector returns the locator this holds: a selector, or a stepped locator.
func (l *PageLocator) Selector() string { return l.identifier() }

// Click activates the element.
func (l *PageLocator) Click(ctx context.Context, options *LocatorClickOptions) error {
	if options != nil && options.ClickCount != nil && *options.ClickCount > 1 {
		for i := 0; i < *options.ClickCount; i++ {
			if err := l.clickOnce(ctx); err != nil {
				return err
			}
		}
		return nil
	}
	return l.clickOnce(ctx)
}

func (l *PageLocator) clickOnce(ctx context.Context) error {
	if err := l.page.tab.Act(ctx, l.identifier(), func(el contracts.Actable) error {
		return el.Click(ctx)
	}); err != nil {
		return fmt.Errorf("click %s: %w", l.selector, err)
	}
	return nil
}

// Fill replaces the element's value.
func (l *PageLocator) Fill(ctx context.Context, value string, options *LocatorFillOptions) error {
	if err := l.page.tab.Act(ctx, l.identifier(), func(el contracts.Actable) error {
		return el.Input(ctx, value)
	}); err != nil {
		return fmt.Errorf("fill %s: %w", l.selector, err)
	}
	return nil
}

// Type focuses the element and inserts text at the caret.
func (l *PageLocator) Type(ctx context.Context, value string, options *LocatorPressOptions) error {
	if err := l.page.tab.Act(ctx, l.identifier(), func(el contracts.Actable) error {
		return el.Focus(ctx)
	}); err != nil {
		return fmt.Errorf("type into %s: %w", l.selector, err)
	}
	if _, err := l.page.browser.inner.SendCDP(ctx, l.page.tab, "Input.insertText", map[string]any{"text": value}); err != nil {
		return fmt.Errorf("type into %s: %w", l.selector, err)
	}
	return nil
}

// Press sends one key to the focused element.
func (l *PageLocator) Press(ctx context.Context, key string, options *LocatorPressOptions) error {
	if err := l.page.tab.Act(ctx, l.identifier(), func(el contracts.Actable) error {
		return el.Focus(ctx)
	}); err != nil {
		return fmt.Errorf("press %s on %s: %w", key, l.selector, err)
	}
	if err := l.page.tab.Keys(ctx, key); err != nil {
		return fmt.Errorf("press %s on %s: %w", key, l.selector, err)
	}
	return nil
}

// Clear empties the element.
func (l *PageLocator) Clear(ctx context.Context, options *LocatorFillOptions) error {
	return l.Fill(ctx, "", options)
}

// Text is the element's visible text.
func (l *PageLocator) Text(ctx context.Context) (string, error) {
	sel, err := l.resolved(ctx)
	if err != nil {
		return "", err
	}
	js := fmt.Sprintf(`(() => { const el = %s; return el ? (el.innerText || el.textContent || "").trim() : ""; })()`, elementJS(sel))
	out, err := l.page.tab.Eval(ctx, js)
	if err != nil {
		return "", fmt.Errorf("text of %s: %w", l.selector, err)
	}
	return out, nil
}

// InnerText is an alias for Text, kept because both names are in the wild.
func (l *PageLocator) InnerText(ctx context.Context) (string, error) { return l.Text(ctx) }

// InputValue is the value a form control holds.
func (l *PageLocator) InputValue(ctx context.Context) (string, error) {
	sel, err := l.resolved(ctx)
	if err != nil {
		return "", err
	}
	js := fmt.Sprintf(`(() => { const el = %s; return el && "value" in el ? String(el.value) : ""; })()`, elementJS(sel))
	out, err := l.page.tab.Eval(ctx, js)
	if err != nil {
		return "", fmt.Errorf("value of %s: %w", l.selector, err)
	}
	return out, nil
}

// IsVisible reports whether the element is rendered and not hidden.
func (l *PageLocator) IsVisible(ctx context.Context) (bool, error) {
	sel, err := l.resolved(ctx)
	if err != nil {
		return false, err
	}
	js := fmt.Sprintf(`(() => {
		const el = %s;
		if (!el) return false;
		const rects = el.getClientRects();
		const st = getComputedStyle(el);
		return rects.length > 0 && st.visibility !== "hidden" && st.display !== "none";
	})()`, elementJS(sel))
	out, err := l.page.tab.Eval(ctx, js)
	if err != nil {
		return false, fmt.Errorf("visibility of %s: %w", l.identifier(), err)
	}
	return out == "true", nil
}

// Count is how many elements the selector matches.
func (l *PageLocator) Count(ctx context.Context) (int, error) {
	sel, err := l.resolved(ctx)
	if err != nil {
		return 0, err
	}
	js := matchCountJS(sel)
	out, err := l.page.tab.Eval(ctx, js)
	if err != nil {
		return 0, fmt.Errorf("count %s: %w", l.selector, err)
	}
	n := 0
	if _, err := fmt.Sscanf(strings.TrimSpace(out), "%d", &n); err != nil {
		return 0, nil
	}
	return n, nil
}

// Check ticks a checkbox or radio, and does nothing if it is already ticked.
func (l *PageLocator) Check(ctx context.Context, options *LocatorClickOptions) error {
	return l.setChecked(ctx, true)
}

// Uncheck clears a checkbox, and does nothing if it is already clear.
func (l *PageLocator) Uncheck(ctx context.Context, options *LocatorClickOptions) error {
	return l.setChecked(ctx, false)
}

func (l *PageLocator) setChecked(ctx context.Context, want bool) error {
	if err := l.page.tab.Act(ctx, l.identifier(), func(el contracts.Actable) error {
		checked, err := el.Checked(ctx)
		if err != nil {
			return err
		}
		if checked == want {
			return nil
		}
		return el.Click(ctx)
	}); err != nil {
		return fmt.Errorf("set %s: %w", l.selector, err)
	}
	return nil
}

// SelectOption picks options by their visible text.
func (l *PageLocator) SelectOption(ctx context.Context, values []string, options *LocatorSelectOptionOptions) error {
	if err := l.page.tab.Act(ctx, l.identifier(), func(el contracts.Actable) error {
		return el.Select(ctx, values, contracts.SelectorText)
	}); err != nil {
		return fmt.Errorf("select %v in %s: %w", values, l.selector, err)
	}
	return nil
}

// Hover moves the pointer over the element.
func (l *PageLocator) Hover(ctx context.Context, options *LocatorClickOptions) error {
	if err := l.page.tab.Act(ctx, l.identifier(), func(el contracts.Actable) error {
		return l.page.tab.Hover(ctx, el)
	}); err != nil {
		return fmt.Errorf("hover %s: %w", l.selector, err)
	}
	return nil
}

// WaitFor blocks until the element is in the requested state.
func (l *PageLocator) WaitFor(ctx context.Context, options *LocatorWaitForOptions) error {
	state := "visible"
	if options != nil && options.State != nil {
		state = *options.State
	}
	var opts *PageWaitForSelectorOptions
	if options != nil {
		opts = &PageWaitForSelectorOptions{State: &state}
		if options.Timeout != nil {
			ms := int(*options.Timeout)
			opts.Timeout = &ms
		}
	} else {
		opts = &PageWaitForSelectorOptions{State: &state}
	}
	return l.page.WaitForSelector(ctx, l.selector, opts)
}

// elementJS is a JavaScript expression that resolves to the element, or null.
func elementJS(selector string) string {
	q, _ := json.Marshal(selector)
	if strings.HasPrefix(selector, "/") {
		return fmt.Sprintf(`document.evaluate(%s, document, null, XPathResult.FIRST_ORDERED_NODE_TYPE, null).singleNodeValue`, q)
	}
	return fmt.Sprintf(`document.querySelector(%s)`, q)
}

// matchCountJS is a JavaScript expression that evaluates to how many elements
// the selector matches.
func matchCountJS(selector string) string {
	q, _ := json.Marshal(selector)
	if strings.HasPrefix(selector, "/") {
		return fmt.Sprintf(`document.evaluate(%s, document, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null).snapshotLength`, q)
	}
	return fmt.Sprintf(`document.querySelectorAll(%s).length`, q)
}
