package browser

import (
	"context"
	"fmt"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
)

// Text locators: the element a person would point at when they say "click Sign
// in".
//
// The rule is the one a reader applies without thinking — the smallest element
// whose words are those words. A div wrapping the whole form also "contains" the
// text, and clicking it is not what anyone meant.

// findByText resolves a text query to an element.
func (t *CDPTab) findByText(ctx context.Context, query contracts.TextQuery) (*rod.Element, error) {
	if query.Text == "" {
		return nil, fmt.Errorf("a text locator needs text")
	}
	js := fmt.Sprintf(`() => {
		const want = %q, exact = %v;
		const norm = (s) => (s || "").replace(/[\u200B\u00AD]/g, "").replace(/\s+/g, " ").trim();
		const wanted = norm(want);
		// Smallest text wins; on a tie the deeper element wins, because a wrapper
		// and the control inside it read the same words and only one of them is
		// what the person meant.
		let best = null, bestLen = Infinity, bestDepth = -1;
		const depthOf = (el) => { let d = 0, p = el; while (p) { d++; p = p.parentElement; } return d; };
		const walk = (root) => {
			for (const el of root.querySelectorAll("*")) {
				const tag = el.tagName.toLowerCase();
				if (tag === "script" || tag === "style" || tag === "noscript" || tag === "template" || tag === "head") continue;
				let value = norm(el.innerText || el.textContent || "");
				if (tag === "input" && /submit|button|reset/i.test(el.type || "")) value = norm(el.value);
				const hit = exact ? value === wanted : (wanted !== "" && value.toLowerCase().includes(wanted.toLowerCase()));
				if (hit) {
					const depth = depthOf(el);
					if (value.length < bestLen || (value.length === bestLen && depth > bestDepth)) {
						best = el; bestLen = value.length; bestDepth = depth;
					}
				}
				if (el.shadowRoot) walk(el.shadowRoot);
			}
		};
		walk(document);
		return best;
	}`, query.Text, query.Exact)

	res, err := t.Page.Context(ctx).Evaluate(&rod.EvalOptions{JS: asJSFunc(js), ByValue: false})
	if err != nil {
		return nil, fmt.Errorf("text locator %q: %w", query.Text, err)
	}
	if res == nil || res.ObjectID == "" {
		return nil, fmt.Errorf("no element reads %q", query.Text)
	}
	el, err := t.Page.Context(ctx).ElementFromObject(res)
	if err != nil {
		return nil, fmt.Errorf("text locator %q: %w", query.Text, err)
	}
	return el.Timeout(defaultActionTimeout), nil
}
