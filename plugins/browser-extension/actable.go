package extension

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"openwebhands/contracts"
)

// extActable is one resolved element, addressed by a CDP objectId and the box the
// extension measured for it. The box is what makes clicks real: an agent that
// clicks by coordinate hits whatever is on top, which is the behaviour a person
// gets and the reason a covered button fails instead of silently "working".
type extActable struct {
	tab      *ExtTab
	objectID string
	x, y     float64
	w, h     float64
	name     string
}

var _ contracts.Actable = (*extActable)(nil)

// call runs a function against the element, in the page.
func (a *extActable) call(ctx context.Context, fn string, args ...any) (json.RawMessage, error) {
	argList := make([]any, 0, len(args))
	for _, v := range args {
		argList = append(argList, map[string]any{"value": v})
	}
	return a.tab.cdp(ctx, "Runtime.callFunctionOn", map[string]any{
		"objectId":            a.objectID,
		"functionDeclaration": fn,
		"arguments":           argList,
		"returnByValue":       true,
		"awaitPromise":        true,
	})
}

func (a *extActable) ScrollIntoView(ctx context.Context) error {
	_, err := a.call(ctx, "function(){ this.scrollIntoView({block:'center', inline:'center'}); return true; }")
	if err != nil {
		return err
	}
	a.refreshBox(ctx)
	return nil
}

// refreshBox re-measures the element after a scroll, so the click lands where the
// element actually is now rather than where it was when it was resolved.
func (a *extActable) refreshBox(ctx context.Context) {
	raw, err := a.call(ctx, "function(){ const r = this.getBoundingClientRect(); return {x:r.left, y:r.top, w:r.width, h:r.height}; }")
	if err != nil {
		return
	}
	var box struct{ X, Y, W, H float64 }
	if json.Unmarshal(rawValue(raw), &box) == nil && box.W >= 0 {
		a.x, a.y, a.w, a.h = box.X, box.Y, box.W, box.H
	}
}

func (a *extActable) Focus(ctx context.Context) error {
	_, err := a.call(ctx, "function(){ this.focus(); return true; }")
	return err
}

// Input replaces what the field holds. It selects first, because the contract is
// replace rather than append — a search box that concatenates is a wrong answer
// that looks like a working one.
func (a *extActable) Input(ctx context.Context, text string) error {
	if err := a.Focus(ctx); err != nil {
		return err
	}
	if _, err := a.call(ctx, "function(){ if (this.select) this.select(); return true; }"); err != nil {
		return err
	}
	_, err := a.tab.cdp(ctx, "Input.insertText", map[string]any{"text": text})
	return err
}

func (a *extActable) Select(ctx context.Context, values []string, by contracts.SelectorType) error {
	want, _ := json.Marshal(values)
	fn := `function(want){
		const values = JSON.parse(want);
		if (!this.options) return false;
		let hit = false;
		for (const opt of this.options) {
			const key = ` + selectorKey(by) + `;
			const on = values.includes(key);
			if (on !== opt.selected) { opt.selected = on; hit = true; }
		}
		if (hit) {
			this.dispatchEvent(new Event('input', {bubbles: true}));
			this.dispatchEvent(new Event('change', {bubbles: true}));
		}
		return hit;
	}`
	_, err := a.call(ctx, fn, string(want))
	return err
}

func selectorKey(by contracts.SelectorType) string {
	if by == contracts.SelectorCSS {
		return "opt.getAttribute('value') || opt.text"
	}
	return "(opt.text || '').trim()"
}

// Click is a real left click at the element's centre.
func (a *extActable) Click(ctx context.Context) error {
	if a.w == 0 && a.h == 0 {
		a.refreshBox(ctx)
	}
	return a.tab.ClickPoint(ctx, a.x+a.w/2, a.y+a.h/2)
}

func (a *extActable) Checked(ctx context.Context) (bool, error) {
	raw, err := a.call(ctx, "function(){ return !!this.checked; }")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(rawValue(raw))) == "true", nil
}

// SetFiles points a file input at paths on the machine running the browser. The
// extension resolves the objectId to a node so the browser opens the file itself;
// nothing is uploaded anywhere.
func (a *extActable) SetFiles(ctx context.Context, paths []string) error {
	raw, err := a.tab.cdp(ctx, "DOM.requestNode", map[string]any{"objectId": a.objectID})
	if err != nil {
		return err
	}
	var node struct {
		NodeID int `json:"nodeId"`
	}
	if err := json.Unmarshal(raw, &node); err != nil {
		return err
	}
	_, err = a.tab.cdp(ctx, "DOM.setFileInputFiles", map[string]any{
		"files": paths, "nodeId": node.NodeID,
	})
	return err
}

func (a *extActable) EvalBool(ctx context.Context, js string) (bool, error) {
	raw, err := a.call(ctx, "function(src){ return !!eval(src); }", js)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(rawValue(raw))) == "true", nil
}

// WaitVisible and WaitEnabled are bounded and short. A control that is not there
// in a couple of seconds is a control that is not there; waiting longer only
// delays the report the caller needs.
func (a *extActable) WaitVisible(ctx context.Context) error {
	raw, err := a.call(ctx, `function(){
		const r = this.getBoundingClientRect();
		const st = getComputedStyle(this);
		const visible = r.width > 0 && r.height > 0 &&
			st.visibility !== 'hidden' && st.display !== 'none' && Number(st.opacity) > 0;
		if (visible) return true;
		const top = document.elementFromPoint(r.left + r.width/2, r.top + r.height/2);
		const covered = top && top !== this && !this.contains(top);
		return visible ? true : (covered ? 'covered' : 'hidden');
	}`)
	if err != nil {
		return err
	}
	switch strings.TrimSpace(string(rawValue(raw))) {
	case "true":
		return nil
	case `"covered"`:
		return fmt.Errorf("%s is covered by another element, so it was not acted on", a.label())
	default:
		return fmt.Errorf("%s is not visible, so it was not acted on", a.label())
	}
}

func (a *extActable) WaitEnabled(ctx context.Context) error {
	raw, err := a.call(ctx, "function(){ return !(this.disabled || this.getAttribute('aria-disabled') === 'true'); }")
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(rawValue(raw))) != "true" {
		return fmt.Errorf("%s is disabled, so it was not acted on", a.label())
	}
	return nil
}

func (a *extActable) label() string {
	if a.name != "" {
		return fmt.Sprintf("%q", a.name)
	}
	return "the control"
}

// rawValue unwraps a Runtime.callFunctionOn reply to its JSON result.
func rawValue(raw json.RawMessage) json.RawMessage {
	var resp struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return []byte("null")
	}
	if len(resp.Result.Value) == 0 {
		return []byte("null")
	}
	return resp.Result.Value
}

// parseChord splits "Control+Shift+A" into the final key and a CDP modifier mask.
func parseChord(spec string) (string, int) {
	parts := strings.Split(spec, "+")
	key := parts[len(parts)-1]
	mods := 0
	for _, p := range parts[:len(parts)-1] {
		switch strings.ToLower(strings.TrimSpace(p)) {
		case "alt":
			mods |= 1
		case "control", "ctrl":
			mods |= 2
		case "meta", "cmd", "command":
			mods |= 4
		case "shift":
			mods |= 8
		}
	}
	return key, mods
}

func codeFor(key string) string {
	switch len(key) {
	case 1:
		if key >= "a" && key <= "z" {
			return "Key" + strings.ToUpper(key)
		}
		if key >= "A" && key <= "Z" {
			return "Key" + key
		}
		if key >= "0" && key <= "9" {
			return "Digit" + key
		}
	}
	named := map[string]string{
		"Enter": "Enter", "Escape": "Escape", "Tab": "Tab", " ": "Space",
		"Backspace": "Backspace", "ArrowUp": "ArrowUp", "ArrowDown": "ArrowDown",
		"ArrowLeft": "ArrowLeft", "ArrowRight": "ArrowRight", "Home": "Home", "End": "End",
	}
	if c, ok := named[key]; ok {
		return c
	}
	return key
}

func vkFor(key string) int {
	if len(key) == 1 {
		up := strings.ToUpper(key)
		if up[0] >= 'A' && up[0] <= 'Z' {
			return int(up[0])
		}
		if up[0] >= '0' && up[0] <= '9' {
			return int(up[0])
		}
	}
	named := map[string]int{
		"Enter": 13, "Escape": 27, "Tab": 9, " ": 32, "Backspace": 8,
		"ArrowLeft": 37, "ArrowUp": 38, "ArrowRight": 39, "ArrowDown": 40,
		"Home": 36, "End": 35,
	}
	if v, ok := named[key]; ok {
		return v
	}
	return 0
}

// waitBox polls until the element has a non-zero box, bounded.
func (a *extActable) waitBox(ctx context.Context, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		a.refreshBox(ctx)
		if a.w > 0 && a.h > 0 {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s has no size on screen, so it was not acted on", a.label())
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}
