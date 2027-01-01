package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/cenkalti/backoff/v7"
	"github.com/go-rod/rod"
)

// Resolving a handle and acting on it.
//
// A handle is a string the model was given; this file turns it back into an
// element, waits until that element is usable, and runs the action. Everything
// here is bounded, because an unbounded wait is indistinguishable from a hang.

// Act resolves a handle identifier, waits until the element is actionable, and
// runs fn. On failure it re-resolves and retries: a page that re-renders between
// Map and Click is the common failure, and re-resolution is the fix. Carrying
// this is the framework's job, not the caller's (Articles VII and XIII).
// actable wraps the driver's element so a plugin can act on a page without importing
// the driver. It is the only place rod.Element crosses into an action callback, and
// it is one line per method on purpose - anything clever here would be somewhere for
// a driver detail to leak.
type actable struct {
	tab      *CDPTab
	el       *rod.Element
	frames   []string
	agentRef bool
	ctx      context.Context
}

func actionFrames(identifier string) []string {
	path, ok := contracts.DecodeDeep(identifier)
	if !ok || len(path.Frames) == 0 {
		return nil
	}
	return append([]string(nil), path.Frames...)
}

func (t *CDPTab) Act(ctx context.Context, identifier string, fn func(contracts.Actable) error) error {
	return retry(ctx, actionAttempts, func() error {
		// Bound each attempt hard, at the one place every action passes through.
		// An element resolved through the deep path comes from a context-bound
		// page and does NOT inherit the page timeout, so rod would otherwise wait
		// forever — precisely the hang the bounded waits exist to prevent. The
		// context bounds it even if a rod call ignores its own timeout.
		actx, cancel := context.WithTimeout(ctx, defaultActionTimeout)
		defer cancel()

		if err := t.Ensure(actx); err != nil {
			return err
		}
		el, err := t.resolveRod(actx, identifier)
		if err != nil {
			return err
		}
		frames := actionFrames(identifier)
		if err := t.scrollFramePathIntoView(actx, frames); err != nil {
			return err
		}
		el = el.Context(actx)
		if err := t.waitActionable(el); err != nil {
			return err
		}
		if err := fn(actable{tab: t, el: el, ctx: actx, frames: frames, agentRef: strings.HasPrefix(identifier, contracts.AgentRefPrefix)}); err != nil {
			return fmt.Errorf("execute target action: %w", err)
		}
		return nil
	})
}

// ActLight runs fn against an element without the actionability ladder. Hovering
// and dragging need the element to exist and to be reachable; they do not need
// it to be enabled, settled and uncovered the way a click does. Waiting for all
// of that before moving a pointer is latency bought with nothing — and hover was
// paying it on every call.
func (t *CDPTab) ActLight(ctx context.Context, identifier string, fn func(contracts.Actable) error) error {
	return retry(ctx, actionAttempts, func() error {
		actx, cancel := context.WithTimeout(ctx, defaultActionTimeout)
		defer cancel()
		if err := t.Ensure(actx); err != nil {
			return err
		}
		el, err := t.resolveRod(actx, identifier)
		if err != nil {
			return err
		}
		frames := actionFrames(identifier)
		if err := t.scrollFramePathIntoView(actx, frames); err != nil {
			return err
		}
		return fn(actable{tab: t, el: el.Context(actx), ctx: actx, frames: frames, agentRef: strings.HasPrefix(identifier, contracts.AgentRefPrefix)})
	})
}

// waitActionable applies the non-pointer preconditions shared by actions: the
// element must be visible, enabled, and no longer moving. Hit-testing belongs in
// ClickAt, after the click action has scrolled the element into view. Doing it
// here incorrectly rejects fills and selects, and tests a stale off-screen point.
// actionabilityError is a control that was found but could not be acted on yet.
// A retry cannot fix it — a disabled button is still disabled 150 ms later — so
// it is reported at once with the stage that failed, and the caller learns why
// instead of paying for a second full wait.
type actionabilityError struct {
	stage  string
	detail string
}

func (t *CDPTab) waitActionable(el *rod.Element) error {
	if err := el.WaitVisible(); err != nil {
		return &actionabilityError{stage: "not visible", detail: shortErr(err)}
	}
	// A disabled target is a definite state, not a missing element. Refuse
	// immediately rather than waiting the entire deadline.
	enabled, err := el.Eval(`()=> !this.matches(':disabled') && !this.closest('[aria-disabled="true"]')`)
	if err != nil {
		return fmt.Errorf("check target enabled state: %w", err)
	}
	if enabled == nil || !enabled.Value.Bool() {
		return &actionabilityError{stage: "disabled", detail: "control is disabled"}
	}
	if err := el.WaitStable(50 * time.Millisecond); err != nil {
		return &actionabilityError{stage: "still moving", detail: shortErr(err)}
	}
	return nil
}

// shortErr keeps one line of a driver error. The full text names rod internals
// and costs tokens without telling the caller anything it can act on.
func shortErr(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if i := strings.IndexByte(msg, '\n'); i > 0 {
		msg = msg[:i]
	}
	if len(msg) > 160 {
		msg = msg[:160] + "..."
	}
	return msg
}

func retry(ctx context.Context, attempts int, fn func() error) error {
	if attempts == 1 {
		return fn()
	}
	op := func() (struct{}, error) {
		err := fn()
		var ce *coveredError
		if errors.As(err, &ce) {
			// Retrying cannot uncover it, so stop now rather than spend the budget.
			return struct{}{}, backoff.Permanent(err)
		}
		var ae *actionabilityError
		if errors.As(err, &ae) {
			// The control is there and cannot be used yet: say so once.
			return struct{}{}, backoff.Permanent(err)
		}
		return struct{}{}, err
	}
	b := backoff.NewExponentialBackOff()
	b.InitialInterval = 150 * time.Millisecond
	_, err := backoff.Retry(ctx, op, backoff.WithBackOff(b), backoff.WithMaxTries(uint(attempts)))
	if err == nil {
		return nil
	}
	var ce *coveredError
	if errors.As(err, &ce) {
		return err
	}
	var ae *actionabilityError
	if errors.As(err, &ae) {
		// One attempt by design: the reason is the answer, not the attempt count.
		return err
	}
	return fmt.Errorf("after %d attempts: %w", attempts, err)
}

// ResolveElement turns a stored handle identifier into a rod element. Handles:
//
//	"/xpath..."    → XPath lookup
//	"ax:role|name" → resolve by ARIA role + accessible name (re-resolves after
//	                  a re-render, so it survives DOM churn)
//	"deep:[...]"   → walk into iframes / shadow roots to the element
//	"#css"         → any other identifier is a CSS selector
//
// ResolveElement returns the element in the contract's vocabulary, which is what a
// plugin may hold. resolveRod is the same lookup, unexported, for the driver's own
// use: Act and ActLight need the rod element because they call driver methods on it
// that a plugin has no business seeing.
func (t *CDPTab) ResolveElement(ctx context.Context, identifier string) (contracts.Actable, error) {
	el, err := t.resolveRod(ctx, identifier)
	if err != nil {
		return nil, err
	}
	return actable{el: el, frames: actionFrames(identifier)}, nil
}

func (t *CDPTab) resolveRod(ctx context.Context, identifier string) (*rod.Element, error) {
	switch {
	case strings.HasPrefix(identifier, contracts.AgentRefPrefix):
		return t.resolveAgentRef(ctx, identifier)
	case strings.HasPrefix(identifier, contracts.BoundRefPrefix):
		return t.resolveBoundTarget(ctx, identifier)
	case strings.HasPrefix(identifier, "/"):
		return t.Page.ElementX(identifier)
	case strings.HasPrefix(identifier, "ax:"):
		role, name, nth := splitAX(identifier)
		return t.findByRoleName(ctx, role, name, nth)
	case strings.HasPrefix(identifier, contracts.DeepPrefix):
		return t.resolveDeep(ctx, identifier)
	case strings.HasPrefix(identifier, contracts.ChainPrefix):
		query, ok := contracts.DecodeChain(identifier)
		if !ok {
			return nil, fmt.Errorf("bad stepped locator")
		}
		return t.resolveChain(ctx, query)
	case strings.HasPrefix(identifier, contracts.AXQueryPrefix):
		query, ok := contracts.DecodeAXQuery(identifier)
		if !ok {
			return nil, fmt.Errorf("bad accessibility query")
		}
		return t.findByAXQuery(ctx, query)
	case strings.HasPrefix(identifier, contracts.TextPrefix):
		query, ok := contracts.DecodeText(identifier)
		if !ok {
			return nil, fmt.Errorf("bad text locator")
		}
		return t.findByText(ctx, query)
	default:
		// Any other identifier is a CSS selector.
		// which meant a handle only worked if an external service had produced it.
		return t.Page.Element(identifier)
	}
}

// recoverFramePanic contains driver panics caused by an iframe disappearing
// between discovery and evaluation. The parent page remains usable, so a lost
// child frame should not take down the daemon or discard other frames.
func recoverFramePanic(fn func() error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("frame scan interrupted: %v", p)
		}
	}()
	return fn()
}

// resolveDeep resolves a deep: locator into a real rod element via its CDP
// object id. Frames are descended at the CDP level (so cross-origin works),
// then shadow roots are walked by script within the final frame. Because the
// result is a real element, ordinary mouse and keyboard actions work on it.
func (t *CDPTab) resolveDeep(ctx context.Context, identifier string) (*rod.Element, error) {
	path, ok := contracts.DecodeDeep(identifier)
	if !ok {
		return nil, fmt.Errorf("bad deep locator")
	}
	cur := t.Page.Context(ctx)
	for _, sel := range path.Frames {
		ifr, err := cur.Element(sel)
		if err != nil {
			return nil, fmt.Errorf("frame %q not found: %w", sel, err)
		}
		child, err := ifr.Frame()
		if err != nil {
			return nil, err
		}
		cur = child.Context(ctx)
	}
	stepsJSON, err := json.Marshal(path.Steps)
	if err != nil {
		return nil, err
	}
	js := fmt.Sprintf(`() => {
		let root = document;
		const steps = %s;
		for (const st of steps) {
			const el = root.querySelector(st.s);
			if (!el) return null;
			if (st.t === 's') { root = el.shadowRoot; if (!root) return null; }
			else { root = el; }
		}
		return root;
	}`, string(stepsJSON))
	res, err := cur.Evaluate(&rod.EvalOptions{JS: js, ByValue: false})
	if err != nil {
		return nil, err
	}
	if res == nil || res.ObjectID == "" {
		return nil, fmt.Errorf("deep element not found")
	}
	el, err := cur.ElementFromObject(res)
	if err != nil {
		return nil, err
	}
	// Carry the action bound: this page was created from a context, not from the
	// timed page, so without this the element has no timeout at all.
	return el.Timeout(defaultActionTimeout), nil
}

// asJSFunc turns a bare JS expression into a function definition, because the
// CDP evaluate path calls the script as a function (a bare expression would be
// invoked as `(<expr>).apply(...)` and fail).
func asJSFunc(js string) string {
	c := strings.TrimSpace(js)
	if c == "" {
		return c
	}
	if isFunctionScript(c) {
		return c
	}
	return "() => (" + c + ")"
}

// isFunctionScript reports whether the script is a function for rod to call,
// rather than an expression to evaluate.
//
// The earlier rule — "contains =>, so it is a function" — was wrong in both
// directions: an expression like Array.from(x).map(v => v) contains an arrow but
// is not a function, and an IIFE like (() => {...})() is an expression too. Both
// made rod call .apply on something that is not callable. So the arrow is only
// taken as a function when the text before it is a parameter list, and a
// parenthesised function must close at the very end.
func isFunctionScript(c string) bool {
	if strings.HasPrefix(c, "function") || strings.HasPrefix(c, "async function") {
		return true
	}
	// An async arrow, "async () => ..." or "async x => ...": judge what follows.
	if strings.HasPrefix(c, "async ") || strings.HasPrefix(c, "async(") {
		if rest := strings.TrimSpace(strings.TrimPrefix(c, "async")); rest != "" && isFunctionScript(rest) {
			return true
		}
	}
	// A top-level arrow: everything before the first "=>" must be a parameter
	// list, never a call or a member access.
	if i := strings.Index(c, "=>"); i >= 0 && arrowParams.MatchString(strings.TrimSpace(c[:i])) {
		return true
	}
	// A parenthesised function expression, "(() => {...})". An IIFE has "()"
	// after the closing paren and is an expression, so it gets wrapped.
	if strings.HasPrefix(c, "(") {
		end := matchingParen(c, 0)
		if end != len(c)-1 {
			return false
		}
		// Parentheses alone do not make an expression callable: ({key: value}) is
		// an object expression and must be wrapped before the CDP call path.
		return isFunctionScript(strings.TrimSpace(c[1:end]))
	}
	return false
}

// matchingParen returns the index of the ")" closing the "(" at start, or -1.
// Parentheses inside string literals are not accounted for; that is acceptable
// because this is only consulted for scripts that begin with "(".
func matchingParen(s string, start int) int {
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// splitAX parses "ax:role|name", with an optional "#n" for the nth element of
// that role and name. Two buttons both called "Submit" are different elements,
// and must be addressable separately or the caller cannot help but misclick.
func splitAX(id string) (role, name string, nth int) {
	body := strings.TrimPrefix(id, "ax:")
	nth = 1
	if i := strings.LastIndex(body, "#"); i >= 0 {
		if n, err := strconv.Atoi(body[i+1:]); err == nil {
			nth = n
			body = body[:i]
		}
	}
	if nth < 1 {
		nth = 1
	}
	if i := strings.Index(body, "|"); i >= 0 {
		return body[:i], body[i+1:], nth
	}
	return body, "", nth
}

// findByRoleName resolves an element from the role and name the accessibility tree
// reported. It uses Chrome's AX tree first so lookup follows the browser's actual
// accessible-name computation, then falls back to DOM matching for mapper aliases.
//
// It walks the document INCLUDING shadow roots. document.querySelectorAll does not
// pierce them, so an element inside a web component was invisible to this lookup —
// which is why a whole class of modern sites could not be acted on. The same rules
// now apply everywhere: a control is a control whether or not it lives inside a
// component.
//
// It returns the element by reference rather than by re-selecting a marker
// attribute, because a CSS selector cannot reach into a shadow root either. The
// first half of that mistake found nothing; the second half would have found the
// wrong thing.
func (t *CDPTab) findByRoleName(ctx context.Context, role, name string, nth int) (*rod.Element, error) {
	if el, err := t.findByAccessibilityRoleName(ctx, role, name, nth); err == nil {
		return el.Timeout(defaultActionTimeout), nil
	}

	js := fmt.Sprintf(`() => {
			const wantRole = %q, rawWantName = %q, wantNth = %d;
			const norm = s => (s || '').trim().replace(/\s+/g, ' ');
			const inputType = el => typeof el.type === 'string' ? el.type.toLowerCase() : '';
			const wantName = norm(rawWantName);
			const all = [];
		const walk = (root) => {
			for (const el of root.querySelectorAll('*')) {
				all.push(el);
				if (el.shadowRoot) walk(el.shadowRoot);
			}
		};
		walk(document);

		const text = el => norm(el && (el.innerText || el.textContent || ''));
		const nameOf = el => {
			const labelledBy = el.getAttribute('aria-labelledby');
			if (labelledBy) {
				const label = labelledBy.split(/\s+/).map(id => text(document.getElementById(id))).filter(Boolean).join(' ');
				if (norm(label)) return norm(label);
			}
			const aria = norm(el.getAttribute('aria-label'));
			if (aria) return aria;
			if (el.labels && el.labels.length) {
				const label = [...el.labels].map(text).filter(Boolean).join(' ');
				if (norm(label)) return norm(label);
			}
				const tag = el.tagName.toLowerCase(), type = inputType(el);
				if (tag === 'a' && roleOf(el) === 'link') {
					const heading = el.querySelector('h1,h2,h3,h4,h5,h6');
				const title = norm(heading && (heading.innerText || heading.textContent || ''));
				const full = text(el);
				if (title && full.length > title.length + 32 && full.includes(title)) return title;
			}
			if (tag === 'img' || (tag === 'input' && type === 'image')) {
				const alt = norm(el.getAttribute('alt'));
				if (alt) return alt;
			}
			const title = norm(el.getAttribute('title'));
			if (title) return title;
			const placeholder = norm(el.getAttribute('placeholder'));
			if (placeholder) return placeholder;
			if (tag === 'input' && ['button','submit','reset'].includes(type) && norm(el.value)) return norm(el.value);
			return norm(text(el) || el.value || '');
		};
		const roleOf = el => {
			const explicit = (el.getAttribute('role') || '').trim().split(/\s+/)[0];
			if (explicit) return explicit;
				const tag = el.tagName.toLowerCase(), type = inputType(el);
				if (tag === 'a' && el.hasAttribute('href')) return 'link';
				if (tag === 'button' || tag === 'summary') return 'button';
			if (tag === 'textarea') return 'textbox';
			if (tag === 'select') return el.multiple ? 'listbox' : 'combobox';
			if (tag === 'option') return 'option';
			if (tag === 'input') {
				if (type === 'checkbox') return 'checkbox';
				if (type === 'radio') return 'radio';
				if (type === 'range') return 'slider';
				if (type === 'button' || type === 'submit' || type === 'reset' || type === 'image') return 'button';
				if (type === 'search') return 'searchbox';
				if (type === 'number') return 'spinbutton';
				if (type !== 'hidden' && type !== 'file') return 'textbox';
			}
			return tag;
		};
		const visible = el => {
			if (el.hidden) return false;
			const s = getComputedStyle(el), r = el.getBoundingClientRect();
			return s.display !== 'none' && s.visibility !== 'hidden' && r.width > 0 && r.height > 0;
		};
		// AX names may come from associated labels, aria-labelledby, image alt text,
		// or normalized whitespace; textContent alone misses all four cases.
		const named = all.filter(el => visible(el) && nameOf(el) === wantName);
		const hits = named.filter(el => wantRole === '*' || roleOf(el) === wantRole);
		return hits[wantNth - 1] || null;
	}`, role, name, nth)

	page := t.Page.Context(ctx)
	res, err := page.Evaluate(&rod.EvalOptions{JS: js, ByValue: false})
	if err != nil {
		return nil, err
	}
	if res == nil || res.ObjectID == "" {
		return nil, fmt.Errorf("no element with role=%q name=%q", role, name)
	}
	el, err := page.ElementFromObject(res)
	if err != nil {
		return nil, err
	}
	return el.Timeout(defaultActionTimeout), nil
}
