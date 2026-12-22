package browser

import (
	"context"
	"fmt"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
)

// Stepped locators: "the button inside the Billing card".
//
// Every step resolves inside the matches of the one before it, which is what
// makes a chain mean the same thing a person means when they point at a card and
// then at the button in it.

// resolveChain resolves a stepped locator to one element.
func (t *CDPTab) resolveChain(ctx context.Context, q contracts.ChainQuery) (*rod.Element, error) {
	steps := append([]contracts.ChainStep(nil), q.Steps...)

	// The first step may be something the page script cannot express — a text
	// locator, an accessibility query, a frame path. Resolve it the normal way,
	// turn it into an XPath, and let the rest of the chain run in the page.
	if isSpecialIdentifier(steps[0].Selector) {
		el, err := t.resolveRod(ctx, steps[0].Selector)
		if err != nil {
			return nil, err
		}
		xpath, err := t.xpathOf(ctx, el)
		if err != nil {
			return nil, err
		}
		steps[0].Selector = xpath
	}

	js := buildChainJS(steps, q)
	res, err := t.Page.Context(ctx).Evaluate(&rod.EvalOptions{JS: asJSFunc(js), ByValue: false})
	if err != nil {
		return nil, fmt.Errorf("stepped locator: %w", err)
	}
	if res == nil || res.ObjectID == "" {
		return nil, fmt.Errorf("stepped locator matched nothing (%d steps)", len(steps))
	}
	el, err := t.Page.Context(ctx).ElementFromObject(res)
	if err != nil {
		return nil, fmt.Errorf("stepped locator: %w", err)
	}
	return el.Timeout(defaultActionTimeout), nil
}

func isSpecialIdentifier(sel string) bool { return !contracts.IsPlainSelector(sel) }

// xpathOf is an element's absolute XPath, so it can be re-found by script.
func (t *CDPTab) xpathOf(ctx context.Context, el *rod.Element) (string, error) {
	res, err := el.Eval(`() => {
		const parts = [];
		let node = this;
		while (node && node.nodeType === 1) {
			let i = 1, sib = node.previousElementSibling;
			while (sib) { if (sib.nodeName === node.nodeName) i++; sib = sib.previousElementSibling; }
			parts.unshift(node.nodeName.toLowerCase() + "[" + i + "]");
			node = node.parentElement;
		}
		return "/" + parts.join("/");
	}`)
	if err != nil {
		return "", fmt.Errorf("xpath of element: %w", err)
	}
	xpath := res.Value.Str()
	if xpath == "" {
		return "", fmt.Errorf("xpath of element: empty")
	}
	return xpath, nil
}

// buildChainJS is the whole chain in one evaluation: each step narrows the set,
// the text filter keeps what a person would keep, and the index picks one.
func buildChainJS(steps []contracts.ChainStep, q contracts.ChainQuery) string {
	encoded := "["
	for i, step := range steps {
		if i > 0 {
			encoded += ","
		}
		encoded += fmt.Sprintf(`{"selector":%q,"hasText":%q,"hasNotText":%q}`, step.Selector, step.HasText, step.HasNotText)
	}
	encoded += "]"
	return fmt.Sprintf(`() => {
		const steps = %s;
		const nth = %d;
		const norm = (s) => (s || "").replace(/[\u200B\u00AD]/g, "").replace(/\s+/g, " ").trim();
		const textOf = (el) => norm(el.innerText || el.textContent || "");
		const queryAll = (root, sel) => {
			const out = [];
			if (sel.charAt(0) === "/") {
				const scope = root === document ? document : root;
				const result = document.evaluate(sel, scope, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null);
				for (let i = 0; i < result.snapshotLength; i++) out.push(result.snapshotItem(i));
				return out;
			}
			const walk = (node) => {
				if (node.querySelectorAll) {
					for (const el of node.querySelectorAll(sel)) out.push(el);
					for (const el of node.querySelectorAll("*")) if (el.shadowRoot) walk(el.shadowRoot);
				}
			};
			walk(root);
			return out;
		};
		let roots = [document], leaves = [];
		for (const step of steps) {
			let found = [];
			for (const root of roots) for (const el of queryAll(root, step.selector)) found.push(el);
			if (step.hasText !== "") {
				const want = norm(step.hasText).toLowerCase();
				found = found.filter((el) => textOf(el).toLowerCase().includes(want));
			}
			if (step.hasNotText !== "") {
				const not = norm(step.hasNotText).toLowerCase();
				found = found.filter((el) => !textOf(el).toLowerCase().includes(not));
			}
			if (found.length === 0) return null;
			roots = found;
			leaves = found;
		}
		return leaves[nth] || null;
	}`, encoded, q.Nth)
}
