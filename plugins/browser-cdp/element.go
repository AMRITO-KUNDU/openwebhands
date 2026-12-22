package browser

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// The Actable surface: what an action plugin may do to one element.
//
// These are the verbs the action plugins call, and nothing above this file knows
// that a rod element is underneath.

func (a actable) ScrollIntoView(ctx context.Context) error {
	return a.el.Context(ctx).ScrollIntoView()
}

func (a actable) Focus(ctx context.Context) error { return a.el.Context(ctx).Focus() }

func (a actable) Input(ctx context.Context, text string) error {
	el := a.el.Context(ctx)
	// rod.Input intentionally types at the current caret; the Actable contract is
	// replace, not append. Select the existing text first so controlled search
	// boxes do not silently concatenate a new query to their default value.
	if err := el.SelectAllText(); err != nil {
		return err
	}
	return el.Input(text)
}

func (a actable) Select(ctx context.Context, values []string, by contracts.SelectorType) error {
	rodBy := rod.SelectorTypeText
	if by == contracts.SelectorCSS {
		rodBy = rod.SelectorTypeCSSSector
	}
	return a.el.Context(ctx).Select(values, true, rodBy)
}

func (a actable) Click(ctx context.Context) error {
	return a.el.Context(ctx).Click(proto.InputMouseButtonLeft, 1)
}

func (a actable) Checked(ctx context.Context) (bool, error) {
	v, err := a.el.Context(ctx).Property("checked")
	if err != nil {
		return false, err
	}
	return v.Bool(), nil
}

func (a actable) SetFiles(ctx context.Context, paths []string) error {
	return a.el.Context(ctx).SetFiles(paths)
}

func (a actable) EvalBool(ctx context.Context, js string) (bool, error) {
	res, err := a.el.Context(ctx).Eval(js)
	if err != nil {
		return false, err
	}
	if res == nil {
		return false, nil
	}
	return res.Value.Bool(), nil
}

func (a actable) WaitVisible(ctx context.Context) error { return a.el.Context(ctx).WaitVisible() }

func (a actable) WaitEnabled(ctx context.Context) error { return a.el.Context(ctx).WaitEnabled() }

// sanitizeName reduces a page-supplied filename to something safe to write.
func sanitizeName(n string) string {
	n = filepath.Base(strings.TrimSpace(n))
	if n == "" || n == "." || n == ".." || n == string(filepath.Separator) {
		return "download"
	}
	return n
}

// uniquePath avoids overwriting an earlier download of the same name.
func uniquePath(p string) string {
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return p
	}
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for i := 2; i < 1000; i++ {
		cand := fmt.Sprintf("%s-%d%s", base, i, ext)
		if _, err := os.Stat(cand); os.IsNotExist(err) {
			return cand
		}
	}
	return p
}

// coverOf reads the classification clickPoint appends to an occluder: "0" paint,
// "1" a route to the same place, "2" a route somewhere else.
func coverOf(occ string) string {
	if i := strings.LastIndex(occ, "|"); i >= 0 {
		return occ[i+1:]
	}
	return "2"
}

// stripCover removes that classification, leaving what to tell the caller.
func stripCover(occ string) string {
	if i := strings.LastIndex(occ, "|"); i >= 0 {
		return occ[:i]
	}
	return occ
}

func modifierKey(m int) string {
	switch m {
	case modAlt:
		return "Alt"
	case modCtrl:
		return "Control"
	case modMeta:
		return "Meta"
	case modShift:
		return "Shift"
	}
	return ""
}

func modifierVK(m int) int {
	switch m {
	case modAlt:
		return 18
	case modCtrl:
		return 17
	case modMeta:
		return 91
	case modShift:
		return 16
	}
	return 0
}

// resolveKey turns a key name into the four fields a CDP key event needs.
func resolveKey(name string) (key, code string, vk int, text string, ok bool) {
	if a, found := keyAliases[strings.ToLower(name)]; found {
		return a.code, a.code, a.vk, a.text, true
	}
	if len(name) == 1 {
		c := name[0]
		switch {
		case c >= 'a' && c <= 'z':
			up := strings.ToUpper(name)
			return name, "Key" + up, int(up[0]), name, true
		case c >= 'A' && c <= 'Z':
			return name, "Key" + name, int(c), name, true
		case c >= '0' && c <= '9':
			return name, "Digit" + name, int(c), name, true
		}
	}
	return "", "", 0, "", false
}

func (t *CDPTab) clickPoint(el *rod.Element) (kind string, x, y float64, occluder string, err error) {
	res, err := el.Eval(`() => {
		const r = this.getBoundingClientRect();
		if (!r.width || !r.height) return 'o:';
		// Hit-test only the part that can receive a real pointer. In particular,
		// never accept a point outside the viewport as a click location.
		const left = Math.max(0, r.left), topY = Math.max(0, r.top);
		const right = Math.min(innerWidth, r.right), bottom = Math.min(innerHeight, r.bottom);
		if (right - left < 1 || bottom - topY < 1) return 'o:outside viewport|2';

		// elementFromPoint stops at a shadow host: for an element inside a web
		// component it returns the host, not the element. Descend through the
		// shadow roots to find what is really on top at that point.
		const probe = (px, py) => {
			let top = document.elementFromPoint(px, py);
			for (let i = 0; top && top.shadowRoot && i < 20; i++) {
				const inner = top.shadowRoot.elementFromPoint(px, py);
				if (!inner || inner === top) break;
				top = inner;
			}
			return top;
		};
			const mine = (top) => {
				if (!top) return false;
				if (top === this || this.contains(top)) return true;
				// A generic ancestor can receive the event instead of this target and
				// leave the apparent click inert. Accept an ancestor only when its nearest
				// actionable element is the same control (for example, a span inside a link).
				const act = nearestActable(top);
				if (act && (act === this || act.contains(this) || this.contains(act))) return true;
				// A host on the chain that reaches this element is how it is reached,
			// not something laid over it.
			for (let n = this.getRootNode(); n && n.host; n = n.host.getRootNode()) {
				if (top === n.host) return true;
			}
			return false;
		};
			const describe = (top) => {
				if (!top) return 'something';
				// innerText forces layout and recursively flattens the entire covered
				// subtree. On large article pages that can stall hit-testing for the
				// action timeout, even though this text is only diagnostic.
				const label = (top.getAttribute('aria-label') || top.getAttribute('title') || top.id || '')
					.trim().replace(/\s+/g, ' ').slice(0, 60);
				return top.tagName.toLowerCase() + ' "' + label + '"';
			};
		// Can anyone act on this element? A cover nobody can act on cannot be the
		// thing the caller meant, so it is not an obstruction — it is just paint.
		const isInteractive = (n) => {
			if (!n || n.nodeType !== 1) return false;
			const tag = n.tagName;
			if (tag === 'A' || tag === 'BUTTON' || tag === 'SELECT' || tag === 'INPUT' ||
				tag === 'TEXTAREA' || tag === 'SUMMARY') return true;
			const role = (n.getAttribute('role') || '').toLowerCase();
			if (['button','link','menuitem','tab','checkbox','radio','option','switch'].includes(role)) return true;
			if (n.hasAttribute('onclick') || n.hasAttribute('onmousedown') || n.hasAttribute('onpointerdown')) return true;
			if (n.hasAttribute('href') || n.hasAttribute('contenteditable')) return true;
			return false;
		};
		const nearestActable = (t) => {
			for (let n = t; n; ) {
				if (isInteractive(n)) return n;
				n = n.parentElement || (n.getRootNode() && n.getRootNode().host);
				if (n === document.body || n === document) break;
			}
			return null;
		};
		// What does the cover lead to?
		//   0  nothing — it is paint, so it cannot be what the caller meant
		//   1  the same thing this element leads to, so reaching it reaches the target
		//   2  something else — a real ambiguity, and the one case worth refusing
		const coverKind = (top) => {
			const a = nearestActable(top);
			if (!a) return '0';
			if (a === this || a.contains(this) || this.contains(a)) return '1';
			return '2';
		};

		// Sample the visible intersection, centre first, then interior points.
		const fx = [0.5, 0.5, 0.5, 0.25, 0.75, 0.25, 0.75, 0.5, 0.5];
		const fy = [0.5, 0.25, 0.75, 0.5, 0.5, 0.25, 0.75, 0.12, 0.88];
		let firstBad = '';
		for (let i = 0; i < fx.length; i++) {
			const px = left + (right - left) * fx[i];
			const py = topY + (bottom - topY) * fy[i];
			if (px < 1 || py < 1 || px >= innerWidth || py >= innerHeight) continue;
			const top = probe(px, py);
			if (mine(top)) {
				return 'p:' + px.toFixed(1) + ',' + py.toFixed(1);
			}
			if (!firstBad) firstBad = describe(top) + '|' + coverKind(top);
		}
		return 'o:' + firstBad;
	}`)
	if err != nil {
		return "", 0, 0, "", err
	}
	if res == nil {
		return "c", 0, 0, "", nil
	}
	raw := res.Value.Str()
	switch {
	case raw == "c":
		return "c", 0, 0, "", nil
	case strings.HasPrefix(raw, "p:"):
		parts := strings.SplitN(strings.TrimPrefix(raw, "p:"), ",", 2)
		if len(parts) != 2 {
			return "c", 0, 0, "", nil
		}
		px, e1 := strconv.ParseFloat(parts[0], 64)
		py, e2 := strconv.ParseFloat(parts[1], 64)
		if e1 != nil || e2 != nil {
			return "c", 0, 0, "", nil
		}
		return "p", px, py, "", nil
	case strings.HasPrefix(raw, "o:"):
		return "o", 0, 0, strings.TrimPrefix(raw, "o:"), nil
	}
	return "c", 0, 0, "", nil
}
