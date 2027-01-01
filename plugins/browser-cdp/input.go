package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod/lib/proto"
)

// Input: the primitives that move a pointer and press a key.
//
// They are kept apart from the session lifecycle because they are the part most
// likely to change — every site that misbehaves teaches something about how a
// real click differs from a synthetic one.

// Hover moves the pointer over an element without pressing, and leaves it there.
// A menu, a tooltip, a hover-only submenu and a nav that expands on hover all
// need this: a click on the trigger either navigates away or does nothing.
//
// The pointer arrives in two small moves rather than one jump, because many menus
// open on a mouseover that a single teleport does not produce, and a short pause
// is left after each so the page can react before the caller looks again.
func (t *CDPTab) Hover(ctx context.Context, el contracts.Actable) error {
	a, ok := el.(actable)
	if !ok {
		return fmt.Errorf("element is not one this driver produced")
	}
	if a.agentRef {
		element := a.contextElement(ctx)
		if err := scrollElement(element); err != nil {
			return err
		}
		point, err := element.Interactable()
		if err != nil {
			return fmt.Errorf("hover target not interactable: %w", err)
		}
		if point == nil {
			return fmt.Errorf("hover target has no point")
		}
		return (proto.InputDispatchMouseEvent{Type: proto.InputDispatchMouseEventTypeMouseMoved, X: point.X, Y: point.Y}).Call(t.Page.Context(element.GetContext()))
	}
	if err := scrollElement(a.contextElement(ctx)); err != nil {
		return err
	}
	res, err := a.el.Eval(`() => {
		const r = this.getBoundingClientRect();
		return (r.width && r.height) ? [r.left + r.width / 2, r.top + r.height / 2] : null;
	}`)
	if err != nil {
		return err
	}
	if res == nil {
		return fmt.Errorf("nothing to hover: the element has no box")
	}
	pt := res.Value.Arr()
	if len(pt) < 2 {
		return fmt.Errorf("nothing to hover: the element has no box")
	}
	x, y := pt[0].Num(), pt[1].Num()
	x, y, err = t.toTopLevelPoint(ctx, a.frames, x, y)
	if err != nil {
		return err
	}
	page := t.Page.Context(ctx)
	move := func(px, py float64) error {
		return proto.InputDispatchMouseEvent{Type: "mouseMoved", X: px, Y: py}.Call(page)
	}
	// A move onto the element, then a one-pixel nudge, which is what fires
	// mouseenter/mouseover on menus that ignore a stationary pointer.
	if err := move(x, y); err != nil {
		return err
	}
	select {
	case <-time.After(60 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := move(x+1, y+1); err != nil {
		return err
	}
	select {
	case <-time.After(60 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}
	return nil
}

// Scroll moves the page by (dx, dy) pixels.
//
// Three ways to do it, tried in order, because "scroll" is not one thing. A
// wheel event at a point is what a real scroll is, and it is the only one that
// scrolls the container under the cursor rather than the document — so a page
// with its own scroll pane behaves. A synthesised gesture covers an engine that
// does not implement the wheel. The document's own scrollBy is the last resort:
// it misses a nested container, but it is better than failing.
func (t *CDPTab) Scroll(ctx context.Context, dx, dy float64) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	// Scroll at the viewport centre, so whatever is under it scrolls.
	cx, cy := 400.0, 300.0
	if v, err := t.Eval(ctx, "JSON.stringify([Math.round(innerWidth/2), Math.round(innerHeight/2)])"); err == nil {
		var pt []float64
		if json.Unmarshal([]byte(v), &pt) == nil && len(pt) == 2 {
			cx, cy = pt[0], pt[1]
		}
	}
	before := t.scrollOffset(ctx)
	wheelCtx, cancelWheel := context.WithTimeout(ctx, 2*time.Second)
	wheelErr := (proto.InputDispatchMouseEvent{
		Type: proto.InputDispatchMouseEventTypeMouseWheel,
		X:    cx, Y: cy, DeltaX: dx, DeltaY: dy,
	}).Call(t.Page.Context(wheelCtx))
	wheelDeadlineErr := wheelCtx.Err()
	cancelWheel()
	if wheelErr != nil && wheelDeadlineErr != nil {
		return fmt.Errorf("scroll wheel outcome unverified: %w", wheelDeadlineErr)
	}
	if wheelErr == nil {
		// A synthetic wheel goes through the compositor, so it lands a frame or
		// two after the call returns. Reporting success before the page has
		// moved makes a caller read the old position and conclude the scroll
		// failed — so wait, briefly, for the document to actually move.
		if before == "" || t.waitScrolled(ctx, before) {
			return nil
		}
	}
	xd, yd := -dx, -dy
	gestureCtx, cancelGesture := context.WithTimeout(ctx, 2*time.Second)
	gestureErr := (proto.InputSynthesizeScrollGesture{
		X: cx, Y: cy, XDistance: &xd, YDistance: &yd,
	}).Call(t.Page.Context(gestureCtx))
	gestureDeadlineErr := gestureCtx.Err()
	cancelGesture()
	if gestureErr != nil && gestureDeadlineErr != nil {
		return fmt.Errorf("scroll gesture outcome unverified: %w", gestureDeadlineErr)
	}
	if gestureErr == nil {
		return nil
	}
	_, err := t.Eval(ctx, fmt.Sprintf("window.scrollBy(%g, %g); 'ok'", dx, dy))
	return err
}

// Keys presses a key or a chord: "Enter", "Escape", "Tab", "Control+A".
//
// A keyboard is not an optional nicety. A form that submits on Enter, a modal
// dismissed with Escape, a list moved through with the arrow keys and a field
// selected with Control+A are all unreachable without one, and no amount of
// clicking substitutes for them.
func (t *CDPTab) Keys(ctx context.Context, spec string) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	mods, main := 0, ""
	for _, part := range strings.Split(spec, "+") {
		switch strings.ToLower(strings.TrimSpace(part)) {
		case "ctrl", "control":
			mods |= modCtrl
		case "alt", "option":
			mods |= modAlt
		case "meta", "cmd", "command", "super":
			mods |= modMeta
		case "shift":
			mods |= modShift
		default:
			main = strings.TrimSpace(part)
		}
	}
	if main == "" {
		return fmt.Errorf("no key in %q", spec)
	}
	key, code, vk, text, ok := resolveKey(main)
	if !ok {
		return fmt.Errorf("unknown key %q", main)
	}
	page := t.Page.Context(ctx)
	send := func(kind proto.InputDispatchKeyEventType, k, c string, v int, txt string, m int) error {
		return proto.InputDispatchKeyEvent{
			Type: kind, Key: k, Code: c, WindowsVirtualKeyCode: v, Text: txt, Modifiers: m,
		}.Call(page)
	}
	// Modifiers go down before the key and up after it, in reverse order — the
	// order a person produces, and the order a page listening for chords expects.
	for _, m := range []int{modAlt, modCtrl, modMeta, modShift} {
		if mods&m != 0 {
			n := modifierKey(m)
			if err := send(proto.InputDispatchKeyEventTypeKeyDown, n, n, modifierVK(m), "", mods); err != nil {
				return err
			}
		}
	}
	if err := send(proto.InputDispatchKeyEventTypeKeyDown, key, code, vk, text, mods); err != nil {
		return err
	}
	if err := send(proto.InputDispatchKeyEventTypeKeyUp, key, code, vk, "", mods); err != nil {
		return err
	}
	for _, m := range []int{modShift, modMeta, modCtrl, modAlt} {
		if mods&m != 0 {
			n := modifierKey(m)
			if err := send(proto.InputDispatchKeyEventTypeKeyUp, n, n, modifierVK(m), "", 0); err != nil {
				return err
			}
		}
	}
	return nil
}

// Drag presses the pointer on an element and moves it by (dx, dy) before
// releasing. Sliders, drag handles, sortable rows and drag-and-drop targets react
// to a sequence of moves between a press and a release — a click is a press and a
// release at one point, which they ignore.
//
// The move is dispatched in steps with a short pause between them, because a page
// watching for a drag reads the intermediate points: one jump from start to end
// is often discarded as a stray move rather than accepted as a drag.
func (t *CDPTab) Drag(ctx context.Context, el contracts.Actable, dx, dy float64) error {
	a, ok := el.(actable)
	if !ok {
		return fmt.Errorf("element is not one this driver produced")
	}
	if err := t.scrollFramePathIntoView(ctx, a.frames); err != nil {
		return err
	}
	if err := scrollElement(a.contextElement(ctx)); err != nil {
		return err
	}
	res, err := a.el.Eval(`() => {
		const r = this.getBoundingClientRect();
		return (r.width && r.height) ? [r.left + r.width / 2, r.top + r.height / 2] : null;
	}`)
	if err != nil {
		return err
	}
	if res == nil {
		return fmt.Errorf("nothing to drag: the element has no box")
	}
	pt := res.Value.Arr()
	if len(pt) < 2 {
		return fmt.Errorf("nothing to drag: the element has no box")
	}
	x0, y0 := pt[0].Num(), pt[1].Num()
	x0, y0, err = t.toTopLevelPoint(ctx, a.frames, x0, y0)
	if err != nil {
		return err
	}

	page := t.Page.Context(ctx)
	send := func(kind proto.InputDispatchMouseEventType, x, y float64, buttons int) error {
		b := buttons
		return proto.InputDispatchMouseEvent{
			Type: kind, X: x, Y: y,
			Button: proto.InputMouseButtonLeft, Buttons: &b, ClickCount: 1,
		}.Call(page)
	}
	if err := send("mouseMoved", x0, y0, 0); err != nil {
		return err
	}
	if err := send("mousePressed", x0, y0, 1); err != nil {
		return err
	}
	const steps = 14
	for i := 1; i <= steps; i++ {
		f := float64(i) / float64(steps)
		if err := send("mouseMoved", x0+dx*f, y0+dy*f, 1); err != nil {
			return err
		}
		select {
		case <-time.After(16 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return send("mouseReleased", x0+dx, y0+dy, 0)
}

// ClickAt clicks the element at a point a click would actually land on. It
// prefers the centre and falls back to an interior point, so a link whose centre
// happens to sit under a sibling image still works.
// ClickPoint dispatches pointer movement, press, and release at an absolute
// viewport coordinate through the browser's input domain.
func (t *CDPTab) ClickPoint(ctx context.Context, x, y float64) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	pg := t.Page.Context(ctx)
	one, zero := 1, 0
	if err := (proto.InputDispatchMouseEvent{
		Type: proto.InputDispatchMouseEventTypeMouseMoved, X: x, Y: y,
	}).Call(pg); err != nil {
		return err
	}
	time.Sleep(40 * time.Millisecond)
	if err := (proto.InputDispatchMouseEvent{
		Type: proto.InputDispatchMouseEventTypeMousePressed, X: x, Y: y,
		Button: proto.InputMouseButtonLeft, Buttons: &one, ClickCount: 1,
	}).Call(pg); err != nil {
		return err
	}
	time.Sleep(60 * time.Millisecond)
	return proto.InputDispatchMouseEvent{
		Type: proto.InputDispatchMouseEventTypeMouseReleased, X: x, Y: y,
		Button: proto.InputMouseButtonLeft, Buttons: &zero, ClickCount: 1,
	}.Call(pg)
}

func (t *CDPTab) ClickAt(ctx context.Context, el contracts.Actable) error {
	a, ok := el.(actable)
	if !ok {
		return fmt.Errorf("element is not one this driver produced")
	}
	kind, x, y, occ, err := t.clickPoint(a.el)
	if err != nil {
		return err
	}
	if kind == "o" {
		switch coverOf(occ) {
		case "0", "1":
			// A physical pointer would hit inert paint (or an ancestor that routes
			// to the same target). Activate the resolved DOM node instead, so a
			// transparent sheet cannot turn a valid target into a false refusal.
			_, err := a.el.Eval("() => { this.click(); return true; }")
			return err
		default:
			// A cover with a different action is ambiguous; do not click through it.
			return &coveredError{what: stripCover(occ)}
		}
	}
	if kind == "c" {
		return a.el.Click(proto.InputMouseButtonLeft, 1)
	}
	x, y, err = t.toTopLevelPoint(ctx, a.frames, x, y)
	if err != nil {
		return err
	}
	return t.ClickPoint(ctx, x, y)
}

// scrollOffset is the document's current scroll position, or "" if it cannot be
// read.
func (t *CDPTab) scrollOffset(ctx context.Context) string {
	out, err := t.Eval(ctx, "window.scrollX + ',' + window.scrollY")
	if err != nil {
		return ""
	}
	return out
}

// waitScrolled waits, boundedly, for the document's scroll position to change.
func (t *CDPTab) waitScrolled(ctx context.Context, before string) bool {
	deadline := time.Now().Add(700 * time.Millisecond)
	for time.Now().Before(deadline) {
		if t.scrollOffset(ctx) != before {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(25 * time.Millisecond):
		}
	}
	return false
}
