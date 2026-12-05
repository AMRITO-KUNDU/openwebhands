package browser

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"openwebhands/contracts"
)

// The page-level capabilities an agent needs to behave like a person: render the
// document it was given, look at the page as a phone would, patch a page it does
// not own, drag something onto something else, and read what came back over the
// wire rather than what was rendered.

// PDF renders the page to PDF bytes.
func (t *CDPTab) PDF(ctx context.Context, opts contracts.PDFOptions) ([]byte, error) {
	params := map[string]any{
		"landscape":         opts.Landscape,
		"printBackground":   opts.PrintBackground,
		"preferCSSPageSize": opts.PreferCSSPageSize,
	}
	if opts.Width > 0 {
		params["paperWidth"] = opts.Width
	}
	if opts.Height > 0 {
		params["paperHeight"] = opts.Height
	}
	if opts.Width == 0 && opts.Height == 0 && opts.Format != "" {
		if w, h, ok := paperSize(opts.Format); ok {
			params["paperWidth"], params["paperHeight"] = w, h
		}
	}
	if opts.Scale > 0 {
		params["scale"] = opts.Scale
	}
	if opts.Margin.Top > 0 {
		params["marginTop"] = opts.Margin.Top
	}
	if opts.Margin.Right > 0 {
		params["marginRight"] = opts.Margin.Right
	}
	if opts.Margin.Bottom > 0 {
		params["marginBottom"] = opts.Margin.Bottom
	}
	if opts.Margin.Left > 0 {
		params["marginLeft"] = opts.Margin.Left
	}
	if opts.DisplayHeaderFooter {
		params["displayHeaderFooter"] = true
		params["headerTemplate"] = opts.HeaderTemplate
		params["footerTemplate"] = opts.FooterTemplate
	}

	raw, err := t.CallCDP(ctx, "Page.printToPDF", params)
	if err != nil {
		return nil, fmt.Errorf("print to PDF: %w", err)
	}
	var out struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("print to PDF: %w", err)
	}
	pdf, err := base64.StdEncoding.DecodeString(out.Data)
	if err != nil {
		return nil, fmt.Errorf("print to PDF: decode: %w", err)
	}
	return pdf, nil
}

// paperSize is a named page size in inches.
func paperSize(format string) (float64, float64, bool) {
	switch strings.ToUpper(strings.TrimSpace(format)) {
	case "A4":
		return 8.27, 11.69, true
	case "A3":
		return 11.69, 16.54, true
	case "A5":
		return 5.83, 8.27, true
	case "LETTER":
		return 8.5, 11, true
	case "LEGAL":
		return 8.5, 14, true
	case "TABLOID":
		return 11, 17, true
	}
	return 0, 0, false
}

// SetViewportSize resizes the emulated viewport.
func (t *CDPTab) SetViewportSize(ctx context.Context, width, height int) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("viewport needs a positive width and height")
	}
	if _, err := t.CallCDP(ctx, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width":             width,
		"height":            height,
		"deviceScaleFactor": 1,
		"mobile":            false,
	}); err != nil {
		return fmt.Errorf("set viewport: %w", err)
	}
	return nil
}

// AddInitScript runs source in every document before the page's own scripts.
func (t *CDPTab) AddInitScript(ctx context.Context, source string) error {
	if strings.TrimSpace(source) == "" {
		return fmt.Errorf("add init script: empty source")
	}
	if _, err := t.CallCDP(ctx, "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": source}); err != nil {
		return fmt.Errorf("add init script: %w", err)
	}
	return nil
}

// SetExtraHTTPHeaders adds headers to every request the page makes.
func (t *CDPTab) SetExtraHTTPHeaders(ctx context.Context, headers map[string]string) error {
	wire := make(map[string]any, len(headers))
	for name, value := range headers {
		wire[name] = value
	}
	if _, err := t.CallCDP(ctx, "Network.setExtraHTTPHeaders", map[string]any{"headers": wire}); err != nil {
		return fmt.Errorf("set extra HTTP headers: %w", err)
	}
	return nil
}

// DragAndDrop drags one element onto another with real mouse events.
//
// A page that listens for pointer moves — a kanban board, a file tree, a slider —
// ignores synthetic drag events; it wants the mouse to travel. So this presses,
// moves in steps, and releases, which is also what a person does.
func (t *CDPTab) DragAndDrop(ctx context.Context, from, to string) error {
	src, err := t.resolveRod(ctx, from)
	if err != nil {
		return fmt.Errorf("drag from %s: %w", from, err)
	}
	dst, err := t.resolveRod(ctx, to)
	if err != nil {
		return fmt.Errorf("drag to %s: %w", to, err)
	}
	if err := src.Context(ctx).ScrollIntoView(); err != nil {
		return fmt.Errorf("drag from %s: scroll into view: %w", from, err)
	}

	start, err := centreOf(src)
	if err != nil {
		return fmt.Errorf("drag from %s: %w", from, err)
	}
	end, err := centreOf(dst)
	if err != nil {
		return fmt.Errorf("drag to %s: %w", to, err)
	}

	// A target below the fold is a target the pointer cannot reach. Scroll until
	// the pair is on screen, then measure again — the scroll moved the source too.
	if w, h, ok := viewportSize(t); ok && (outside(end, w, h) || outside(start, w, h)) {
		dy := math.Min(start.Y, end.Y) - 80
		if err := t.Scroll(ctx, 0, dy); err != nil {
			return fmt.Errorf("drag: scroll the pair into view: %w", err)
		}
		if start, err = centreOf(src); err != nil {
			return fmt.Errorf("drag from %s: %w", from, err)
		}
		if end, err = centreOf(dst); err != nil {
			return fmt.Errorf("drag to %s: %w", to, err)
		}
	}

	page := t.Page.Context(ctx)
	if err := page.Mouse.MoveTo(start); err != nil {
		return fmt.Errorf("drag: move to source: %w", err)
	}
	if err := page.Mouse.Down(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("drag: press: %w", err)
	}
	if err := page.Mouse.MoveLinear(end, 12); err != nil {
		_ = page.Mouse.Up(proto.InputMouseButtonLeft, 1)
		return fmt.Errorf("drag: move to target: %w", err)
	}
	if err := page.Mouse.Up(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("drag: release: %w", err)
	}
	return nil
}

// centreOf is the element's centre in viewport coordinates.
func centreOf(el *rod.Element) (proto.Point, error) {
	res, err := el.Eval(`() => {
		const r = this.getBoundingClientRect();
		return ((r.left + r.width / 2) | 0) + "," + ((r.top + r.height / 2) | 0);
	}`)
	if err != nil {
		return proto.Point{}, err
	}
	parts := strings.Split(res.Value.Str(), ",")
	if len(parts) != 2 {
		return proto.Point{}, fmt.Errorf("unexpected element geometry %q", res.Value.Str())
	}
	x, errX := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	y, errY := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if errX != nil || errY != nil {
		return proto.Point{}, fmt.Errorf("unexpected element geometry %q", res.Value.Str())
	}
	return proto.Point{X: x, Y: y}, nil
}

func viewportSize(t *CDPTab) (float64, float64, bool) {
	out, err := t.Eval(context.Background(), `(() => innerWidth + "," + innerHeight)()`)
	if err != nil {
		return 0, 0, false
	}
	parts := strings.Split(out, ",")
	if len(parts) != 2 {
		return 0, 0, false
	}
	w, errW := strconv.ParseFloat(parts[0], 64)
	h, errH := strconv.ParseFloat(parts[1], 64)
	if errW != nil || errH != nil {
		return 0, 0, false
	}
	return w, h, true
}

func outside(p proto.Point, w, h float64) bool {
	return p.X < 0 || p.Y < 0 || p.X > w || p.Y > h
}

// DocumentResponse is the main-document response of the last navigation.
func (t *CDPTab) DocumentResponse(ctx context.Context) (contracts.ResponseInfo, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.lastResponse == nil {
		return contracts.ResponseInfo{}, false
	}
	info := *t.lastResponse
	if info.Headers != nil {
		headers := make(map[string]string, len(info.Headers))
		for k, v := range info.Headers {
			headers[k] = v
		}
		info.Headers = headers
	}
	return info, true
}

// ResponseBody fetches a response body by its request id.
func (t *CDPTab) ResponseBody(ctx context.Context, requestID string) ([]byte, error) {
	if strings.TrimSpace(requestID) == "" {
		return nil, fmt.Errorf("no request id: the response is not known")
	}
	raw, err := t.CallCDP(ctx, "Network.getResponseBody", map[string]any{"requestId": requestID})
	if err != nil {
		return nil, fmt.Errorf("response body: %w", err)
	}
	var out struct {
		Body          string `json:"body"`
		Base64Encoded bool   `json:"base64Encoded"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("response body: %w", err)
	}
	if out.Base64Encoded {
		body, err := base64.StdEncoding.DecodeString(out.Body)
		if err != nil {
			return nil, fmt.Errorf("response body: decode: %w", err)
		}
		return body, nil
	}
	return []byte(out.Body), nil
}

// ClearCookies removes every cookie the browser holds.
//
// It runs against a page session rather than the browser target: Network is a
// per-target domain, and asking the browser itself for it fails with
// "Network.clearBrowserCookies wasn't found".
func (b *CDPBrowser) ClearCookies(ctx context.Context) error {
	if err := b.connect(ctx); err != nil {
		return err
	}
	tabs, err := b.Tabs(ctx)
	if err != nil {
		return fmt.Errorf("clear cookies: %w", err)
	}
	if len(tabs) == 0 {
		tab, err := b.NewTab(ctx)
		if err != nil {
			return fmt.Errorf("clear cookies: open a page: %w", err)
		}
		tabs = []contracts.Tab{tab}
	}
	tab, ok := tabs[0].(*CDPTab)
	if !ok {
		return fmt.Errorf("clear cookies: unsupported tab type %T", tabs[0])
	}
	if _, err := tab.CallCDP(ctx, "Network.clearBrowserCookies", map[string]any{}); err != nil {
		return fmt.Errorf("clear cookies: %w", err)
	}
	return nil
}
