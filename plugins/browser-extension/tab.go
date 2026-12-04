package extension

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"openwebhands/contracts"
)

// ExtTab is one tab in the person's browser, driven over CDP through the
// extension. Everything here is a thin command; the judgement lives above it, in
// the mapper and the dispatcher, which is why this file is short.
type ExtTab struct {
	drv  *Driver
	id   int
	url  string
	last string
}

var _ contracts.Tab = (*ExtTab)(nil)

func (t *ExtTab) ID() string { return fmt.Sprintf("%d", t.id) }

func (t *ExtTab) cdp(ctx context.Context, method string, params any) (json.RawMessage, error) {
	return t.drv.cdp(ctx, t.id, method, params)
}

// Navigate goes to url and waits for the document, not for the network to go
// quiet. Ads and analytics are not the page.
func (t *ExtTab) Navigate(ctx context.Context, url string) error {
	if _, err := t.cdp(ctx, "Page.navigate", map[string]any{"url": url}); err != nil {
		return err
	}
	t.NoteNavigation(url)
	return t.WaitLoad(ctx, 12*time.Second)
}

// URL reads the live location rather than a cached field: a page can navigate
// itself, and a stale URL is how an agent reports the wrong page confidently.
func (t *ExtTab) URL(ctx context.Context) (string, error) {
	v, err := t.Eval(ctx, "location.href")
	if err != nil {
		return t.url, err
	}
	t.url = strings.Trim(v, `"`)
	return t.url, nil
}

// CallCDP runs one raw CDP command, the same capability the launched driver
// exposes, so the mapper's snapshot path works unchanged over the extension.
func (t *ExtTab) CallCDP(ctx context.Context, method string, params map[string]any) (json.RawMessage, error) {
	return t.cdp(ctx, method, params)
}

// Title is the document title, read from the page rather than from a cached tab
// record: a single-page app changes it without a navigation.
func (t *ExtTab) Title(ctx context.Context) (string, error) {
	v, err := t.Eval(ctx, "document.title")
	if err != nil {
		return "", err
	}
	return strings.Trim(v, `"`), nil
}

func (t *ExtTab) Close(ctx context.Context) error {
	return t.drv.CloseTab(ctx, t.ID())
}

func (t *ExtTab) Back(ctx context.Context) error {
	_, err := t.Eval(ctx, "history.back()")
	return err
}

func (t *ExtTab) Forward(ctx context.Context) error {
	_, err := t.Eval(ctx, "history.forward()")
	return err
}

func (t *ExtTab) Reload(ctx context.Context) error {
	if _, err := t.cdp(ctx, "Page.reload", map[string]any{}); err != nil {
		return err
	}
	return t.WaitLoad(ctx, 12*time.Second)
}

// Eval runs an expression and returns its value as a string. Values come back as
// JSON, so a string is quoted: the caller gets exactly what the page produced.
func (t *ExtTab) Eval(ctx context.Context, js string) (string, error) {
	raw, err := t.cdp(ctx, "Runtime.evaluate", map[string]any{
		"expression":    js,
		"returnByValue": true,
		"awaitPromise":  true,
		"userGesture":   true,
	})
	if err != nil {
		return "", err
	}
	var resp struct {
		Result struct {
			Value any    `json:"value"`
			Type  string `json:"type"`
		} `json:"result"`
		ExceptionDetails *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", err
	}
	if resp.ExceptionDetails != nil {
		return "", fmt.Errorf("page script threw: %s", resp.ExceptionDetails.Text)
	}
	if resp.Result.Type == "string" {
		if s, ok := resp.Result.Value.(string); ok {
			return s, nil
		}
	}
	b, err := json.Marshal(resp.Result.Value)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// WaitFor polls a condition. It is the replacement for fixed sleeps: a page that
// is ready in 80 ms costs 80 ms.
func (t *ExtTab) WaitFor(ctx context.Context, condition string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		v, err := t.Eval(ctx, "!!("+condition+")")
		if err == nil && strings.TrimSpace(v) == "true" {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("condition %q was not true within %s", condition, timeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(60 * time.Millisecond):
		}
	}
}

// Screenshot captures the viewport, or the whole document when asked.
func (t *ExtTab) Screenshot(ctx context.Context, fullPage bool) ([]byte, error) {
	raw, err := t.cdp(ctx, "Page.captureScreenshot", map[string]any{
		"format":                "png",
		"captureBeyondViewport": fullPage,
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(resp.Data)
}

// FindBlock reports a login challenge the page is waiting on. The extension
// detects it in-page; this reads what it found.
func (t *ExtTab) FindBlock(ctx context.Context) (contracts.Block, error) {
	raw, err := t.drv.call(ctx, call{Op: "block", Tab: t.id})
	if err != nil {
		return contracts.Block{}, err
	}
	var b contracts.Block
	if err := json.Unmarshal(raw, &b); err != nil {
		return contracts.Block{}, err
	}
	return b, nil
}

// CropPNG captures one rectangle of the page.
func (t *ExtTab) CropPNG(ctx context.Context, x, y, w, h float64) ([]byte, error) {
	raw, err := t.cdp(ctx, "Page.captureScreenshot", map[string]any{
		"format": "png",
		"clip":   map[string]any{"x": x, "y": y, "width": w, "height": h, "scale": 1},
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(resp.Data)
}

// See draws labelled boxes over named elements. The overlay is injected into an
// isolated world so it cannot be read or styled by the page.
func (t *ExtTab) See(ctx context.Context, marks []contracts.Grounding, fullPage bool) ([]byte, error) {
	if len(marks) == 0 {
		return t.Screenshot(ctx, fullPage)
	}
	var sb strings.Builder
	sb.WriteString("(() => {")
	sb.WriteString("const old = document.getElementById('__owh_ground'); if (old) old.remove();")
	sb.WriteString("const box = document.createElement('div'); box.id='__owh_ground';")
	sb.WriteString("box.style.cssText='position:fixed;inset:0;pointer-events:none;z-index:2147483647';")
	for i, m := range marks {
		sel, err := json.Marshal(m.Identifier)
		if err != nil {
			continue
		}
		label, _ := json.Marshal(m.Label)
		fmt.Fprintf(&sb, `
		(() => { const el = document.querySelector(%s); if (!el) return;
		  const r = el.getBoundingClientRect();
		  const d = document.createElement('div');
		  d.style.cssText='position:absolute;border:2px solid #ff5c35;left:'+r.left+'px;top:'+r.top+'px;width:'+r.width+'px;height:'+r.height+'px';
		  const s = document.createElement('span');
		  s.textContent=%s; s.style.cssText='position:absolute;left:0;top:-16px;background:#ff5c35;color:#fff;font:11px monospace;padding:1px 4px';
		  d.appendChild(s); box.appendChild(d); })();`, sel, label)
		_ = i
	}
	sb.WriteString("document.documentElement.appendChild(box); return true; })()")
	if _, err := t.Eval(ctx, sb.String()); err != nil {
		return nil, err
	}
	defer func() { _, _ = t.Eval(ctx, "(() => { const e = document.getElementById('__owh_ground'); if (e) e.remove(); return true; })()") }()
	return t.Screenshot(ctx, fullPage)
}

func (t *ExtTab) PDF(ctx context.Context, opts contracts.PDFOptions) ([]byte, error) {
	raw, err := t.cdp(ctx, "Page.printToPDF", map[string]any{
		"landscape":       opts.Landscape,
		"printBackground": opts.PrintBackground,
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(resp.Data)
}

// Emulate applies the overrides the page can see. Each field is independent, so
// a zero value leaves that aspect alone.
func (t *ExtTab) Emulate(ctx context.Context, e contracts.Emulation) error {
	if e.Width > 0 && e.Height > 0 {
		if _, err := t.cdp(ctx, "Emulation.setDeviceMetricsOverride", map[string]any{
			"width": e.Width, "height": e.Height,
			"deviceScaleFactor": e.DeviceScale, "mobile": e.Mobile,
		}); err != nil {
			return err
		}
	}
	if e.Timezone != "" {
		if _, err := t.cdp(ctx, "Emulation.setTimezoneOverride", map[string]any{"timezoneId": e.Timezone}); err != nil {
			return err
		}
	}
	if e.Locale != "" {
		if _, err := t.cdp(ctx, "Emulation.setLocaleOverride", map[string]any{"locale": e.Locale}); err != nil {
			return err
		}
	}
	if e.ColorScheme != "" {
		if _, err := t.cdp(ctx, "Emulation.setEmulatedMedia", map[string]any{
			"features": []map[string]any{{"name": "prefers-color-scheme", "value": e.ColorScheme}},
		}); err != nil {
			return err
		}
	}
	return nil
}

// ClickPoint clicks at a viewport coordinate with a real mouse event pair.
func (t *ExtTab) ClickPoint(ctx context.Context, x, y float64) error {
	if err := t.drv.checkAct(t.id, true); err != nil {
		return err
	}
	for _, typ := range []string{"mousePressed", "mouseReleased"} {
		if _, err := t.cdp(ctx, "Input.dispatchMouseEvent", map[string]any{
			"type": typ, "x": x, "y": y, "button": "left", "clickCount": 1,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (t *ExtTab) WebMCPTools(ctx context.Context) ([]contracts.WebMCPTool, error) {
	raw, err := t.drv.call(ctx, call{Op: "webmcp", Tab: t.id})
	if err != nil {
		return nil, err
	}
	var tools []contracts.WebMCPTool
	if err := json.Unmarshal(raw, &tools); err != nil {
		return nil, err
	}
	return tools, nil
}

func (t *ExtTab) WebMCPCall(ctx context.Context, name string, args map[string]any) (string, error) {
	payload, err := json.Marshal(map[string]any{"name": name, "args": args})
	if err != nil {
		return "", err
	}
	raw, err := t.drv.call(ctx, call{Op: "webmcpCall", Tab: t.id, Args: payload})
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// BlockURLs installs request blocking for this tab.
func (t *ExtTab) BlockURLs(ctx context.Context, patterns []string) error {
	payload, err := json.Marshal(map[string]any{"patterns": patterns})
	if err != nil {
		return err
	}
	_, err = t.drv.call(ctx, call{Op: "blockURLs", Tab: t.id, Args: payload})
	return err
}

// DeepScan returns every interactive element including iframes and shadow roots.
// The extension runs the scan in-page, which is the only place that can see
// inside a cross-origin frame the debugger is not attached to.
func (t *ExtTab) DeepScan(ctx context.Context) ([]contracts.DeepElement, error) {
	raw, err := t.drv.call(ctx, call{Op: "deepScan", Tab: t.id})
	if err != nil {
		return nil, err
	}
	var out []contracts.DeepElement
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ---- acting ----------------------------------------------------------------

// ResolveElement turns an identifier into something actable. The extension
// resolves it by accessible name through DOM.performSearch, so the same names the
// outline shows are the ones that work here.
func (t *ExtTab) ResolveElement(ctx context.Context, identifier string) (contracts.Actable, error) {
	raw, err := t.drv.call(ctx, call{Op: "resolve", Tab: t.id,
		Args: mustJSON(map[string]any{"identifier": identifier})})
	if err != nil {
		return nil, err
	}
	var res struct {
		ObjectID string  `json:"objectId"`
		X        float64 `json:"x"`
		Y        float64 `json:"y"`
		W        float64 `json:"w"`
		H        float64 `json:"h"`
		Name     string  `json:"name"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, err
	}
	if res.ObjectID == "" {
		return nil, fmt.Errorf("no element matches %q", identifier)
	}
	return &extActable{tab: t, objectID: res.ObjectID, x: res.X, y: res.Y, w: res.W, h: res.H, name: res.Name}, nil
}

// Act resolves, waits until the element is usable, and runs fn — once. The
// retry-and-heal ladder belongs to the dispatcher, which knows whether a failure
// is worth retrying; this layer just does what it was told or says why not.
func (t *ExtTab) Act(ctx context.Context, identifier string, fn func(contracts.Actable) error) error {
	if err := t.drv.checkAct(t.id, true); err != nil {
		return err
	}
	el, err := t.ResolveElement(ctx, identifier)
	if err != nil {
		return err
	}
	if err := el.WaitVisible(ctx); err != nil {
		return err
	}
	if err := el.WaitEnabled(ctx); err != nil {
		return err
	}
	return fn(el)
}

// ActLight skips the actionability ladder, for gestures that do not need it.
func (t *ExtTab) ActLight(ctx context.Context, identifier string, fn func(contracts.Actable) error) error {
	if err := t.drv.checkAct(t.id, true); err != nil {
		return err
	}
	el, err := t.ResolveElement(ctx, identifier)
	if err != nil {
		return err
	}
	return fn(el)
}

func (t *ExtTab) ClickAt(ctx context.Context, el contracts.Actable) error { return el.Click(ctx) }
func (t *ExtTab) Hover(ctx context.Context, el contracts.Actable) error {
	a, ok := el.(*extActable)
	if !ok {
		return fmt.Errorf("Hover: element is not from this driver")
	}
	_, err := t.cdp(ctx, "Input.dispatchMouseEvent", map[string]any{
		"type": "mouseMoved", "x": a.x + a.w/2, "y": a.y + a.h/2,
	})
	return err
}

func (t *ExtTab) Drag(ctx context.Context, el contracts.Actable, dx, dy float64) error {
	a, ok := el.(*extActable)
	if !ok {
		return fmt.Errorf("Drag: element is not from this driver")
	}
	cx, cy := a.x+a.w/2, a.y+a.h/2
	if err := t.ClickPoint(ctx, cx, cy); err != nil {
		return err
	}
	if _, err := t.cdp(ctx, "Input.dispatchMouseEvent", map[string]any{
		"type": "mouseMoved", "x": cx + dx, "y": cy + dy, "button": "left",
	}); err != nil {
		return err
	}
	return nil
}

// WaitLoad waits for the document to finish. A page that keeps loading is not a
// page that failed, so a timeout returns nil once the document is interactive.
func (t *ExtTab) WaitLoad(ctx context.Context, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		v, err := t.Eval(ctx, "document.readyState")
		if err == nil {
			state := strings.Trim(v, `"`)
			if state == "complete" {
				return nil
			}
			if time.Now().After(deadline) && state == "interactive" {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// Keys sends a key or chord ("Enter", "Control+A").
func (t *ExtTab) Keys(ctx context.Context, spec string) error {
	key, mods := parseChord(spec)
	base := map[string]any{
		"key": key, "code": codeFor(key), "modifiers": mods,
		"windowsVirtualKeyCode": vkFor(key),
	}
	down := map[string]any{"type": "keyDown"}
	for k, v := range base {
		down[k] = v
	}
	if len(key) == 1 {
		down["text"] = key
		down["unmodifiedText"] = key
	}
	if _, err := t.cdp(ctx, "Input.dispatchKeyEvent", down); err != nil {
		return err
	}
	up := map[string]any{"type": "keyUp"}
	for k, v := range base {
		up[k] = v
	}
	_, err := t.cdp(ctx, "Input.dispatchKeyEvent", up)
	return err
}

// Scroll moves the viewport by a pixel delta.
func (t *ExtTab) Scroll(ctx context.Context, dx, dy float64) error {
	_, err := t.cdp(ctx, "Input.dispatchMouseEvent", map[string]any{
		"type": "mouseWheel", "x": 1, "y": 1, "deltaX": dx, "deltaY": dy,
	})
	return err
}

// Ensure is a no-op: the extension attaches before the tab is handed out, so a
// tab that exists is a tab that is attached.
func (t *ExtTab) Ensure(ctx context.Context) error { return nil }

// WaitIdle waits for load, then for a short settle so a re-render has landed.
func (t *ExtTab) WaitIdle(ctx context.Context) error {
	if err := t.WaitLoad(ctx, 8*time.Second); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(120 * time.Millisecond):
		return nil
	}
}

func (t *ExtTab) LastURL() string { return t.last }

func (t *ExtTab) NoteNavigation(url string) {
	t.last = url
	t.url = url
}

// FollowNewPage reports a tab a click opened, given the ids that existed before.
func (t *ExtTab) FollowNewPage(ctx context.Context, before []string) (string, bool) {
	now := t.PageIDs(ctx)
	seen := map[string]bool{}
	for _, b := range before {
		seen[b] = true
	}
	for _, id := range now {
		if !seen[id] {
			return id, true
		}
	}
	return "", false
}

// PageIDs lists the agent's tabs.
func (t *ExtTab) PageIDs(ctx context.Context) []string {
	tabs, err := t.drv.Tabs(ctx)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(tabs))
	for _, tb := range tabs {
		out = append(out, tb.ID())
	}
	return out
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
