package browser

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// The Actable surface: what an action plugin may do to one element.
//
// These are the verbs the action plugins call, and nothing above this file knows
// that a rod element is underneath.

// The callback may pass the original, longer request context. Preserve
// the deadline bound by Act/ActLight instead of resetting Rod to that context.
func (a actable) contextElement(ctx context.Context) *rod.Element {
	if a.ctx != nil {
		return a.el.Context(a.ctx)
	}
	return a.el.Context(ctx)
}

// Native scrolling avoids Rod's requestAnimationFrame wait, which may not
// tick while a headed window is occluded. Pointer input still checks geometry
// and the hit target after scrolling.
func scrollElement(el *rod.Element) error {
	if err := (proto.DOMScrollIntoViewIfNeeded{ObjectID: el.Object.ObjectID}).Call(el); err != nil {
		return fmt.Errorf("scroll target into view: %w", err)
	}
	return nil
}

func (a actable) ScrollIntoView(ctx context.Context) error {
	return scrollElement(a.contextElement(ctx))
}

func (a actable) Focus(ctx context.Context) error {
	el := a.contextElement(ctx)
	if err := scrollElement(el); err != nil {
		return err
	}
	if err := (proto.DOMFocus{ObjectID: el.Object.ObjectID}).Call(el); err != nil {
		return fmt.Errorf("focus target: %w", err)
	}
	return nil
}

func (a actable) Input(ctx context.Context, text string) error {
	return a.editText(ctx, text, true)
}

func (a actable) editText(ctx context.Context, text string, replace bool) error {
	el := a.contextElement(ctx)
	if err := a.Focus(ctx); err != nil {
		return err
	}
	if err := el.WaitEnabled(); err != nil {
		return fmt.Errorf("wait for enabled input: %w", err)
	}
	if err := el.WaitWritable(); err != nil {
		return fmt.Errorf("wait for writable input: %w", err)
	}
	focused, err := el.Eval(`() => this.matches(':focus') || this.getRootNode().activeElement === this`)
	if err != nil || focused == nil || !focused.Value.Bool() {
		if err != nil {
			return fmt.Errorf("check input focus: %w", err)
		}
		return fmt.Errorf("target did not receive focus")
	}
	if replace {
		if _, err := el.Eval(`() => {
			if (this.isContentEditable) {
				const r = document.createRange(); r.selectNodeContents(this);
				const s = this.getRootNode().getSelection?.() || document.getSelection(); s.removeAllRanges(); s.addRange(r);
			} else { this.select(); }
		}`); err != nil {
			return fmt.Errorf("select existing input: %w", err)
		}
	}
	page := el.Page().Context(el.GetContext())
	if replace && text == "" {
		for _, kind := range []proto.InputDispatchKeyEventType{proto.InputDispatchKeyEventTypeRawKeyDown, proto.InputDispatchKeyEventTypeKeyUp} {
			if err := (proto.InputDispatchKeyEvent{Type: kind, Key: "Backspace", Code: "Backspace", WindowsVirtualKeyCode: 8}).Call(page); err != nil {
				return fmt.Errorf("clear input outcome unverified: %w", err)
			}
		}
	} else if err := (proto.InputInsertText{Text: text}).Call(page); err != nil {
		return fmt.Errorf("text input outcome unverified: %w", err)
	}
	// Preserve the existing fill contract's change notification. Native CDP
	// input already dispatches the input event; do not dispatch it twice.
	if _, err := el.Eval(`() => this.dispatchEvent(new Event('change', {bubbles:true}))`); err != nil {
		return fmt.Errorf("text entered; change notification unverified: %w", err)
	}
	return nil
}

func (a actable) Select(ctx context.Context, values []string, by contracts.SelectorType) error {
	rodBy := rod.SelectorTypeText
	if by == contracts.SelectorCSS {
		rodBy = rod.SelectorTypeCSSSector
	}
	return a.contextElement(ctx).Select(values, true, rodBy)
}

func (a actable) Click(ctx context.Context) error {
	return a.AgentClick(ctx, "left", 1)
}

// AgentClick performs real pointer actions. A known covered node fails now
// instead of retrying a pointer hit for seconds. Rod retains the physical
// click path for same-origin frames and open shadow roots.
func (a actable) AgentClick(ctx context.Context, button string, count int) error {
	if count != 1 && count != 2 {
		return fmt.Errorf("click count must be 1 or 2")
	}
	var b proto.InputMouseButton
	switch button {
	case "left", "":
		b = proto.InputMouseButtonLeft
	case "right":
		b = proto.InputMouseButtonRight
	case "middle":
		b = proto.InputMouseButtonMiddle
	default:
		return fmt.Errorf("unsupported mouse button %q", button)
	}
	el := a.contextElement(ctx)
	if err := scrollElement(el); err != nil {
		return err
	}
	page := el.Page().Context(el.GetContext())
	if a.tab != nil && a.tab.Page != nil {
		page = a.tab.Page.Context(el.GetContext())
	}
	if err := (proto.PageBringToFront{}).Call(page); err != nil {
		return fmt.Errorf("activate click target: %w", err)
	}
	if err := el.WaitStable(50 * time.Millisecond); err != nil {
		return fmt.Errorf("wait for scrolled target geometry: %w", err)
	}
	point, err := el.Interactable()
	if err != nil {
		var covered *rod.CoveredError
		if errors.As(err, &covered) {
			// Rod tests one interior point. If only that point is covered,
			// try other genuinely exposed points on a top-document control.
			// Never synthesize DOM clicks or target a different control.
			if done, fallbackErr := clickExposedPoint(el, b, count); done || fallbackErr != nil {
				return fallbackErr
			}
			return &coveredError{what: describeCover(ctx, covered.Element)}
		}
		return &actionabilityError{stage: "not interactable", detail: shortErr(err)}
	}
	// Rod's Mouse object retains its original page context even when the
	// Element is deadline-bound. Dispatch the checked physical point directly
	// through the active, bounded page instead.
	if point == nil {
		return fmt.Errorf("click target has no point")
	}
	if err := (proto.InputDispatchMouseEvent{Type: proto.InputDispatchMouseEventTypeMouseMoved, X: point.X, Y: point.Y}).Call(page); err != nil {
		return fmt.Errorf("pointer move: %w", err)
	}
	checked, err := el.Interactable()
	if err != nil || checked == nil || checked.X != point.X || checked.Y != point.Y {
		return fmt.Errorf("click target changed after pointer movement; refresh snapshot")
	}
	return dispatchCheckedClick(page, *point, b, count)
}

// Strict fallback for partly occluded controls. The hit must be the very
// same element or a noninteractive descendant, never an ancestor/overlay.
// Frames and shadow roots retain Rod's own coordinate handling.
const exposedPointJS = `(checkX, checkY) => {
  if (window.top !== window || this.getRootNode() !== document ||
      getComputedStyle(this).pointerEvents === "none") return null;
  const rect=this.getBoundingClientRect();
  const left=Math.max(0,rect.left),top=Math.max(0,rect.top),right=Math.min(innerWidth,rect.right),bottom=Math.min(innerHeight,rect.bottom);
  if(right-left<2||bottom-top<2)return null;
  const valid=(x,y)=>{
    if(x<left||x>=right||y<top||y>=bottom)return false;
    const hit=document.elementFromPoint(x,y);
    if(!hit)return false;
    if(hit===this)return true;
    if(!this.contains(hit))return false;
    const action=hit.closest('a,button,input,select,textarea,summary,[role="button"],[role="link"],[role="checkbox"],[role="radio"],[role="switch"],[role="option"],[role="tab"],[onclick],[contenteditable]');
    return !action||action===this||!this.contains(action);
  };
  if(checkX!==null)return valid(checkX,checkY)?[checkX,checkY]:null;
  for(const [fx,fy] of [[.25,.5],[.75,.5],[.5,.25],[.5,.75],[.15,.15],[.85,.15],[.15,.85],[.85,.85]]){
    const x=left+(right-left)*fx,y=top+(bottom-top)*fy;
    if(valid(x,y))return [x,y];
  }
  return null;
}`

func clickExposedPoint(el *rod.Element, button proto.InputMouseButton, count int) (bool, error) {
	res, err := el.Eval(exposedPointJS, nil, nil)
	if err != nil || res == nil || len(res.Value.Arr()) != 2 {
		return false, nil
	}
	a := res.Value.Arr()
	pt := proto.Point{X: a[0].Num(), Y: a[1].Num()}
	page := el.Page().Context(el.GetContext())
	if err = (proto.InputDispatchMouseEvent{Type: proto.InputDispatchMouseEventTypeMouseMoved, X: pt.X, Y: pt.Y}).Call(page); err != nil {
		return false, err
	}
	// Mouse movement may reveal a menu. Hit-test again immediately before input.
	checked, err := el.Eval(exposedPointJS, pt.X, pt.Y)
	if err != nil || checked == nil || len(checked.Value.Arr()) != 2 {
		return false, nil
	}
	return true, dispatchCheckedClick(page, pt, button, count)
}

func dispatchCheckedClick(page *rod.Page, pt proto.Point, button proto.InputMouseButton, count int) error {
	buttons := 1
	switch button {
	case proto.InputMouseButtonRight:
		buttons = 2
	case proto.InputMouseButtonMiddle:
		buttons = 4
	}
	if err := (proto.InputDispatchMouseEvent{Type: proto.InputDispatchMouseEventTypeMousePressed, X: pt.X, Y: pt.Y, Button: button, Buttons: &buttons, ClickCount: count}).Call(page); err != nil {
		return fmt.Errorf("click press outcome unverified: %w", err)
	}
	zero := 0
	if err := (proto.InputDispatchMouseEvent{Type: proto.InputDispatchMouseEventTypeMouseReleased, X: pt.X, Y: pt.Y, Button: button, Buttons: &zero, ClickCount: count}).Call(page); err != nil {
		return fmt.Errorf("click release outcome unverified: %w", err)
	}
	return nil
}

// describeCover exposes only bounded, human-readable identifying text of the
// actual hit-tested blocker. It never clicks through the blocker, guesses an
// actionable reference, or includes form values / HTML.
func describeCover(ctx context.Context, el *rod.Element) string {
	if el == nil {
		return "another element"
	}
	bounded, cancel := context.WithTimeout(ctx, 400*time.Millisecond)
	defer cancel()
	label, err := el.Context(bounded).Eval(`() => {
	  const n = this.closest('button,a,[role="button"],[role="dialog"],dialog,[aria-label]') || this;
	  const role = n.getAttribute('role') || n.tagName.toLowerCase();
	  const name = (n.getAttribute('aria-label') || n.getAttribute('title') ||
	    n.id || (n.matches('button,a,[role=button]') ? n.textContent || '' : '')).replace(/\s+/g,' ').trim().slice(0,100);
	  return role + (name ? ' "' + name + '"' : '');
	}`)
	if err != nil || label == nil || label.Value.Str() == "" {
		return "another element"
	}
	return label.Value.Str()
}

func (a actable) Checked(ctx context.Context) (bool, error) {
	v, err := a.contextElement(ctx).Property("checked")
	if err != nil {
		return false, err
	}
	return v.Bool(), nil
}

func (a actable) SetFiles(ctx context.Context, paths []string) error {
	return a.contextElement(ctx).SetFiles(paths)
}

func (a actable) EvalBool(ctx context.Context, js string) (bool, error) {
	res, err := a.contextElement(ctx).Eval(js)
	if err != nil {
		return false, err
	}
	if res == nil {
		return false, nil
	}
	return res.Value.Bool(), nil
}

func (a actable) WaitVisible(ctx context.Context) error { return a.contextElement(ctx).WaitVisible() }

func (a actable) WaitEnabled(ctx context.Context) error { return a.contextElement(ctx).WaitEnabled() }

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
