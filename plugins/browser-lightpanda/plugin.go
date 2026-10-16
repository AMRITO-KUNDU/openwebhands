package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/launcher/flags"
	"github.com/go-rod/rod/lib/proto"
	"agentbrowser/contracts"
)

var tabCounter int64

// LightpandaBrowser implements contracts.Browser using go-rod over CDP. The
// connection is established lazily on first use, so the process starts (and
// serves tools/list) even before a browser is reachable.
type LightpandaBrowser struct {
	mu        sync.Mutex
	client    *rod.Browser
	tabs      []*LightpandaTab
	current   *LightpandaTab
	cdpURL    string
	headless  bool
	mode      string
	proxy     string
	userAgent string
	extraArgs []string
}

// LightpandaTab wraps rod.Page to implement contracts.Tab. Page is populated on
// first use (see Ensure).
type LightpandaTab struct {
	Page    *rod.Page // Exported for action plugins to access
	id      string
	browser *LightpandaBrowser

	// Watchdog buffers: what the page did, captured by the event layer.
	mu        sync.Mutex
	console   []contracts.ConsoleMessage
	network   []contracts.NetworkEvent
	dialogs   []contracts.Dialog
	maxEvents int
}

// NewLightpandaBrowser creates a new LightpandaBrowser instance.
func NewLightpandaBrowser(cdpURL string) *LightpandaBrowser {
	if cdpURL == "" {
		cdpURL = "ws://127.0.0.1:9222"
	}
	return &LightpandaBrowser{cdpURL: cdpURL}
}

// Launch records configuration. The connection is deferred, so startup never
// depends on a browser being up.
func (b *LightpandaBrowser) Launch(ctx context.Context, cfg contracts.LaunchConfig) error {
	b.headless = cfg.Headless
	b.mode = cfg.Mode
	b.proxy = cfg.Proxy
	b.userAgent = cfg.UserAgent
	b.extraArgs = cfg.ExtraArgs
	return nil
}

// connect establishes the CDP connection if it is not already open.
func (b *LightpandaBrowser) connect(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.client != nil {
		return nil
	}
	if b.mode == "launch" {
		l := launcher.New().Headless(b.headless)
		if b.proxy != "" {
			l = l.Proxy(b.proxy)
		}
		for _, a := range b.extraArgs {
			name := strings.TrimLeft(a, "-")
			if i := strings.Index(name, "="); i >= 0 {
				l = l.Set(flags.Flag(name[:i]), name[i+1:])
			} else {
				l = l.Set(flags.Flag(name))
			}
		}
		url, err := l.Launch()
		if err != nil {
			return fmt.Errorf("launching browser: %w", err)
		}
		client := rod.New().ControlURL(url)
		if err := client.Connect(); err != nil {
			return fmt.Errorf("connecting to launched browser: %w", err)
		}
		b.client = client
		return nil
	}

	hostPort := "127.0.0.1:9222"
	if h, ok := cdpHostPort(b.cdpURL); ok {
		hostPort = h
	}
	conn, err := net.DialTimeout("tcp", hostPort, 3*time.Second)
	if err != nil {
		return fmt.Errorf("CDP server not reachable at %s. Run scripts/setup-lightpanda.sh first: %w", hostPort, err)
	}
	conn.Close()

	client := rod.New().ControlURL(b.cdpURL)
	if err := client.Connect(); err != nil {
		return fmt.Errorf("failed to connect to CDP server at %s: %w", b.cdpURL, err)
	}
	b.client = client
	return nil
}

// NewTab creates a lazily-initialised tab and makes it current.
func (b *LightpandaBrowser) NewTab(ctx context.Context) (contracts.Tab, error) {
	id := atomic.AddInt64(&tabCounter, 1)
	t := &LightpandaTab{id: fmt.Sprintf("tab-%d", id), browser: b, maxEvents: 500}
	b.mu.Lock()
	b.tabs = append(b.tabs, t)
	b.current = t
	b.mu.Unlock()
	return t, nil
}

// OpenTab is an alias for NewTab.
func (b *LightpandaBrowser) OpenTab(ctx context.Context) (contracts.Tab, error) {
	return b.NewTab(ctx)
}

// Tabs returns all open tabs.
func (b *LightpandaBrowser) Tabs(ctx context.Context) ([]contracts.Tab, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]contracts.Tab, 0, len(b.tabs))
	for _, t := range b.tabs {
		out = append(out, t)
	}
	return out, nil
}

// CurrentTab returns the active tab.
func (b *LightpandaBrowser) CurrentTab(ctx context.Context) (contracts.Tab, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.current == nil {
		return nil, fmt.Errorf("no open tab")
	}
	return b.current, nil
}

// SwitchTab makes the tab with the given id current.
func (b *LightpandaBrowser) SwitchTab(ctx context.Context, id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, t := range b.tabs {
		if t.id == id {
			b.current = t
			return nil
		}
	}
	return fmt.Errorf("no tab with id %q", id)
}

// CloseTab closes the tab with the given id.
func (b *LightpandaBrowser) CloseTab(ctx context.Context, id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	for i, t := range b.tabs {
		if t.id == id {
			_ = t.Close(ctx)
			b.tabs = append(b.tabs[:i], b.tabs[i+1:]...)
			if b.current == t {
				if len(b.tabs) > 0 {
					b.current = b.tabs[len(b.tabs)-1]
				} else {
					b.current = nil
				}
			}
			return nil
		}
	}
	return fmt.Errorf("no tab with id %q", id)
}

// SendCDP is intentionally not implemented at this layer; use the high-level
// Browser/Tab API or go-rod directly.
func (b *LightpandaBrowser) SendCDP(ctx context.Context, tab contracts.Tab, method string, params any) (any, error) {
	return nil, fmt.Errorf("SendCDP is not implemented; use the high-level Browser/Tab API")
}

// GetCookies returns all cookies visible to the browser.
func (b *LightpandaBrowser) GetCookies(ctx context.Context) ([]contracts.Cookie, error) {
	if err := b.connect(ctx); err != nil {
		return nil, err
	}
	cs, err := b.client.GetCookies()
	if err != nil {
		return nil, err
	}
	out := make([]contracts.Cookie, 0, len(cs))
	for _, c := range cs {
		out = append(out, contracts.Cookie{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   c.Domain,
			Path:     c.Path,
			Expires:  float64(c.Expires),
			HTTPOnly: c.HTTPOnly,
			Secure:   c.Secure,
		})
	}
	return out, nil
}

// SetCookies applies cookies to the browser.
func (b *LightpandaBrowser) SetCookies(ctx context.Context, cookies []contracts.Cookie) error {
	if err := b.connect(ctx); err != nil {
		return err
	}
	params := make([]*proto.NetworkCookieParam, 0, len(cookies))
	for _, c := range cookies {
		params = append(params, &proto.NetworkCookieParam{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   c.Domain,
			Path:     c.Path,
			HTTPOnly: c.HTTPOnly,
			Secure:   c.Secure,
			Expires:  proto.TimeSinceEpoch(c.Expires),
		})
	}
	return b.client.SetCookies(params)
}

// Close detaches from the browser. It deliberately does NOT call
// Browser.Close(), which sends `Browser.close` over CDP and would kill a browser
// we merely attached to — such as the user's own Chrome (Constitution, VI).
func (b *LightpandaBrowser) Close(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.client = nil
	return nil
}

// ---- Tab ----

// Ensure connects (if needed) and opens the page on first use.
func (t *LightpandaTab) Ensure(ctx context.Context) error {
	if t.Page != nil {
		return nil
	}
	if err := t.browser.connect(ctx); err != nil {
		return err
	}
	t.browser.mu.Lock()
	defer t.browser.mu.Unlock()
	if t.Page != nil {
		return nil
	}
	page, err := t.browser.client.Page(proto.TargetCreateTarget{URL: "about:blank"})
	if err != nil {
		return err
	}
	// Bound every rod wait. rod's default is to wait forever, which turns a
	// missing element into a hung run — the opposite of bullet-proof.
	t.Page = page.Timeout(defaultActionTimeout)
	t.applyUserAgent()
	t.startWatchers()
	return nil
}

func (t *LightpandaTab) ID() string { return t.id }

// Navigate navigates to the given URL.
func (t *LightpandaTab) Navigate(ctx context.Context, url string) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	return t.Page.Navigate(url)
}

// URL returns the current page URL.
func (t *LightpandaTab) URL(ctx context.Context) (string, error) {
	if err := t.Ensure(ctx); err != nil {
		return "", err
	}
	info, err := t.Page.Info()
	if err != nil {
		return "", err
	}
	return info.URL, nil
}

// Eval runs a JavaScript expression and returns its value as a string.
func (t *LightpandaTab) Eval(ctx context.Context, js string) (string, error) {
	if err := t.Ensure(ctx); err != nil {
		return "", err
	}
	res, err := t.Page.Context(ctx).Eval(asJSFunc(js))
	if err != nil {
		return "", err
	}
	if res == nil {
		return "", nil
	}
	return res.Value.Str(), nil
}

// Close closes the tab.
func (t *LightpandaTab) Close(ctx context.Context) error {
	if t.Page == nil {
		return nil
	}
	return t.Page.Close()
}

// Back navigates to the previous page in history.
func (t *LightpandaTab) Back(ctx context.Context) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	return t.Page.NavigateBack()
}

// Forward navigates to the next page in history.
func (t *LightpandaTab) Forward(ctx context.Context) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	return t.Page.NavigateForward()
}

// Reload reloads the current page.
func (t *LightpandaTab) Reload(ctx context.Context) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	return t.Page.Reload()
}

// WaitFor blocks until `condition` (a JS expression) is truthy or the timeout
// elapses.
func (t *LightpandaTab) WaitFor(ctx context.Context, condition string, timeout time.Duration) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return t.Page.Context(ctx).Timeout(timeout).Wait(&rod.EvalOptions{JS: asJSFunc(condition), ByValue: true})
}

// Screenshot captures the page as PNG bytes (the whole page if fullPage).
func (t *LightpandaTab) Screenshot(ctx context.Context, fullPage bool) ([]byte, error) {
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	return t.Page.Context(ctx).Screenshot(fullPage, nil)
}

// PDF renders the page to PDF bytes.
func (t *LightpandaTab) PDF(ctx context.Context, opts contracts.PDFOptions) ([]byte, error) {
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	r, err := t.Page.Context(ctx).PDF(&proto.PagePrintToPDF{
		Landscape:       opts.Landscape,
		PrintBackground: opts.PrintBackground,
	})
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

// Emulate overrides device metrics, locale, geolocation, colour scheme and
// network state over CDP. Zero values leave that override untouched.
func (t *LightpandaTab) Emulate(ctx context.Context, e contracts.Emulation) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	p := t.Page
	if e.Width > 0 && e.Height > 0 {
		dsf := e.DeviceScale
		if dsf == 0 {
			dsf = 1
		}
		if err := (proto.EmulationSetDeviceMetricsOverride{
			Width: e.Width, Height: e.Height, DeviceScaleFactor: dsf, Mobile: e.Mobile,
		}).Call(p); err != nil {
			return err
		}
	}
	if e.UserAgent != "" {
		if err := (proto.EmulationSetUserAgentOverride{UserAgent: e.UserAgent}).Call(p); err != nil {
			return err
		}
	}
	if e.Timezone != "" {
		if err := (proto.EmulationSetTimezoneOverride{TimezoneID: e.Timezone}).Call(p); err != nil {
			return err
		}
	}
	if e.Locale != "" {
		if err := (proto.EmulationSetLocaleOverride{Locale: e.Locale}).Call(p); err != nil {
			return err
		}
	}
	if e.Latitude != 0 || e.Longitude != 0 {
		lat, lon, acc := e.Latitude, e.Longitude, 1.0
		if err := (proto.EmulationSetGeolocationOverride{Latitude: &lat, Longitude: &lon, Accuracy: &acc}).Call(p); err != nil {
			return err
		}
	}
	if e.ColorScheme != "" {
		if err := (proto.EmulationSetEmulatedMedia{
			Features: []*proto.EmulationMediaFeature{{Name: "prefers-color-scheme", Value: e.ColorScheme}},
		}).Call(p); err != nil {
			return err
		}
	}
	if e.Offline {
		if err := (proto.NetworkEmulateNetworkConditions{Offline: true}).Call(p); err != nil {
			return err
		}
	}
	return nil
}

// BlockURLs blocks requests whose URL matches any of the given patterns.
func (t *LightpandaTab) BlockURLs(ctx context.Context, patterns []string) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	return proto.NetworkSetBlockedURLs{Urls: patterns}.Call(t.Page)
}

// Console returns the console messages captured so far.
func (t *LightpandaTab) Console() []contracts.ConsoleMessage {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]contracts.ConsoleMessage, len(t.console))
	copy(out, t.console)
	return out
}

// Network returns the network requests observed so far.
func (t *LightpandaTab) Network() []contracts.NetworkEvent {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]contracts.NetworkEvent, len(t.network))
	copy(out, t.network)
	return out
}

// Dialogs returns the JavaScript dialogs seen so far.
func (t *LightpandaTab) Dialogs() []contracts.Dialog {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]contracts.Dialog, len(t.dialogs))
	copy(out, t.dialogs)
	return out
}

// ClearEvents empties the console, network and dialog buffers.
func (t *LightpandaTab) ClearEvents() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.console = nil
	t.network = nil
	t.dialogs = nil
}

// applyUserAgent overrides the user agent over CDP, which works in attach mode
// too (a launch flag would not).
func (t *LightpandaTab) applyUserAgent() {
	if t.browser.userAgent == "" {
		return
	}
	_ = proto.EmulationSetUserAgentOverride{UserAgent: t.browser.userAgent}.Call(t.Page)
}

// startWatchers subscribes to console, network and dialog events, so the
// framework records what the page does — and so a blocking dialog is
// auto-dismissed rather than hanging the run.
func (t *LightpandaTab) startWatchers() {
	page := t.Page
	_ = proto.RuntimeEnable{}.Call(page)
	_ = proto.NetworkEnable{}.Call(page)
	_ = proto.PageEnable{}.Call(page)

	page.EachEvent(
		func(e *proto.RuntimeConsoleAPICalled) {
			parts := make([]string, 0, len(e.Args))
			for _, a := range e.Args {
				parts = append(parts, remoteObjectText(a))
			}
			t.recordConsole(string(e.Type), strings.Join(parts, " "))
		},
		func(e *proto.NetworkRequestWillBeSent) {
			if e.Request != nil {
				t.recordNetwork(e.Request.Method, e.Request.URL)
			}
		},
		func(e *proto.PageJavascriptDialogOpening) {
			t.recordDialog(string(e.Type), e.Message)
			// Auto-dismiss: a dialog with no handler stalls page execution.
			_ = proto.PageHandleJavaScriptDialog{Accept: false, PromptText: ""}.Call(page)
		},
	)()
}

func (t *LightpandaTab) recordConsole(level, text string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.console = appendCappedConsole(t.console, contracts.ConsoleMessage{Level: level, Text: text, Time: time.Now()}, t.maxEvents)
}

func (t *LightpandaTab) recordNetwork(method, url string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.network = appendCappedNetwork(t.network, contracts.NetworkEvent{Method: method, URL: url, Time: time.Now()}, t.maxEvents)
}

func (t *LightpandaTab) recordDialog(typ, msg string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.dialogs = append(t.dialogs, contracts.Dialog{Type: typ, Message: msg, Handled: true, Time: time.Now()})
}

// remoteObjectText renders a console argument to text.
func remoteObjectText(o *proto.RuntimeRemoteObject) string {
	if o == nil || o.Value.Nil() {
		return ""
	}
	return o.Value.Str()
}

// appendCappedConsole appends and trims the buffer to max (0 = unbounded).
func appendCappedConsole(buf []contracts.ConsoleMessage, m contracts.ConsoleMessage, max int) []contracts.ConsoleMessage {
	buf = append(buf, m)
	if max > 0 && len(buf) > max {
		buf = buf[len(buf)-max:]
	}
	return buf
}

// appendCappedNetwork appends and trims the buffer to max (0 = unbounded).
func appendCappedNetwork(buf []contracts.NetworkEvent, e contracts.NetworkEvent, max int) []contracts.NetworkEvent {
	buf = append(buf, e)
	if max > 0 && len(buf) > max {
		buf = buf[len(buf)-max:]
	}
	return buf
}

const (
	// defaultActionTimeout bounds every element/page wait.
	defaultActionTimeout = 30 * time.Second
	// actionAttempts is how many times an action re-resolves before giving up.
	actionAttempts = 3
)

// Act resolves a handle identifier, waits until the element is actionable, and
// runs fn. On failure it re-resolves and retries: a page that re-renders between
// Map and Click is the common failure, and re-resolution is the fix. Carrying
// this is the framework's job, not the caller's (Articles VII and XIII).
func (t *LightpandaTab) Act(ctx context.Context, identifier string, fn func(*rod.Element) error) error {
	return retry(ctx, actionAttempts, func() error {
		if err := t.Ensure(ctx); err != nil {
			return err
		}
		el, err := t.ResolveElement(ctx, identifier)
		if err != nil {
			return err
		}
		if err := el.WaitVisible(); err != nil {
			return err
		}
		if err := el.WaitEnabled(); err != nil {
			return err
		}
		return fn(el)
	})
}

// retry runs fn up to attempts times with linear backoff, returning the last
// error. It is the mechanical part of the resilience layer: a bounded policy,
// not a decision about what to do (Article XIII).
func retry(ctx context.Context, attempts int, fn func() error) error {
	var lastErr error
	for i := 0; i < attempts; i++ {
		if i > 0 {
			select {
			case <-time.After(time.Duration(150*i) * time.Millisecond):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if err := fn(); err != nil {
			lastErr = err
			continue
		}
		return nil
	}
	return fmt.Errorf("after %d attempts: %w", attempts, lastErr)
}

// ResolveElement turns a stored handle identifier into a rod element. Handles:
//
//	"/xpath..."    → XPath lookup
//	"ax:role|name" → resolve by ARIA role + accessible name (re-resolves after
//	                  a re-render, so it survives DOM churn)
//	"deep:[...]"   → walk into iframes / shadow roots to the element
//	otherwise      → PinchTab ref (data-pinchtab-ref attribute)
func (t *LightpandaTab) ResolveElement(ctx context.Context, identifier string) (*rod.Element, error) {
	switch {
	case strings.HasPrefix(identifier, "/"):
		return t.Page.ElementX(identifier)
	case strings.HasPrefix(identifier, "ax:"):
		role, name := splitAX(identifier)
		return t.findByRoleName(role, name)
	case strings.HasPrefix(identifier, contracts.DeepPrefix):
		return t.resolveDeep(ctx, identifier)
	default:
		return t.Page.Element(fmt.Sprintf("[data-pinchtab-ref=%q]", identifier))
	}
}

// scanFrameJS runs inside one frame and returns its interactive elements (with
// shadow paths) and the CSS selectors of the iframes it contains, so the caller
// can descend into them at the CDP level.
const scanFrameJS = `() => {
	const tags = new Set(['a','button','input','select','textarea','option']);
	const roles = new Set(['button','link','textbox','checkbox','radio','combobox','menuitem','tab','switch','searchbox','slider','spinbutton']);
	const norm = s => (s || '').trim().replace(/\s+/g, ' ');
	const cssPath = el => {
		const parts = [];
		while (el && el.nodeType === 1) {
			const tag = el.tagName.toLowerCase();
			let i = 1, s = el.previousElementSibling;
			while (s) { if (s.tagName === el.tagName) i++; s = s.previousElementSibling; }
			parts.unshift(tag + ':nth-of-type(' + i + ')');
			el = el.parentElement;
		}
		return parts.join(' > ');
	};
	const els = [];
	const frames = [];
	const walk = (root, steps, depth) => {
		if (depth > 6 || els.length >= 80) return;
		let nodes;
		try { nodes = root.querySelectorAll('*'); } catch (e) { return; }
		for (const el of nodes) {
			const tag = el.tagName.toLowerCase();
			if (tag === 'iframe' && root === document) { frames.push(cssPath(el)); continue; }
			const role = el.getAttribute('role') || tag;
			const name = norm(el.getAttribute('aria-label') || el.value || el.textContent || '');
			if ((tags.has(tag) || roles.has(role)) && name) {
				els.push({ role: role, name: name, steps: steps.concat([{ t: 'e', s: cssPath(el) }]) });
			}
			if (el.shadowRoot) walk(el.shadowRoot, steps.concat([{ t: 's', s: cssPath(el) }]), depth + 1);
		}
	};
	walk(document, [], 0);
	return JSON.stringify({ els: els, frames: frames });
}`

// DeepScan returns every interactive element in the page - top document, open
// shadow roots, and iframes including cross-origin ones - each with a path that
// can be re-resolved.
func (t *LightpandaTab) DeepScan(ctx context.Context) ([]contracts.DeepElement, error) {
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	var out []contracts.DeepElement
	t.scanFrame(ctx, t.Page, nil, 0, &out)
	return out, nil
}

func (t *LightpandaTab) scanFrame(ctx context.Context, page *rod.Page, frameSels []string, depth int, out *[]contracts.DeepElement) {
	if depth > 4 || len(*out) >= 80 {
		return
	}
	raw, err := page.Context(ctx).Eval(asJSFunc(scanFrameJS))
	if err != nil {
		return
	}
	var res struct {
		Els []struct {
			Role  string               `json:"role"`
			Name  string               `json:"name"`
			Steps []contracts.DeepStep `json:"steps"`
		} `json:"els"`
		Frames []string `json:"frames"`
	}
	if s := raw.Value.Str(); s != "" {
		if err := json.Unmarshal([]byte(s), &res); err != nil {
			return
		}
	}
	for _, e := range res.Els {
		*out = append(*out, contracts.DeepElement{
			Role: e.Role, Name: e.Name,
			Path: contracts.DeepPath{Frames: frameSels, Steps: e.Steps},
		})
	}
	for _, fsel := range res.Frames {
		ifr, err := page.Context(ctx).Element(fsel)
		if err != nil {
			continue
		}
		child, err := ifr.Frame()
		if err != nil {
			continue
		}
		next := make([]string, len(frameSels), len(frameSels)+1)
		copy(next, frameSels)
		next = append(next, fsel)
		t.scanFrame(ctx, child, next, depth+1, out)
	}
}

// resolveDeep resolves a deep: locator into a real rod element via its CDP
// object id. Frames are descended at the CDP level (so cross-origin works),
// then shadow roots are walked by script within the final frame. Because the
// result is a real element, ordinary mouse and keyboard actions work on it.
func (t *LightpandaTab) resolveDeep(ctx context.Context, identifier string) (*rod.Element, error) {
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
	return cur.ElementFromObject(res)
}

// asJSFunc turns a bare JS expression into a function definition, because the
// CDP evaluate path calls the script as a function (a bare expression would be
// invoked as `(<expr>).apply(...)` and fail).
func asJSFunc(js string) string {
	c := strings.TrimSpace(js)
	if c == "" {
		return c
	}
	if strings.HasPrefix(c, "function") || strings.HasPrefix(c, "async") || strings.Contains(c, "=>") {
		return c
	}
	return "() => (" + c + ")"
}

func splitAX(id string) (role, name string) {
	body := strings.TrimPrefix(id, "ax:")
	if i := strings.Index(body, "|"); i >= 0 {
		return body[:i], body[i+1:]
	}
	return body, ""
}

// findByRoleName locates an element by ARIA role + accessible name using a
// temporary marker attribute, then clears it.
func (t *LightpandaTab) findByRoleName(role, name string) (*rod.Element, error) {
	// Prefer an element whose explicit/computed role matches; fall back to the
	// first element with the same accessible name. The fallback matters because
	// implicit roles differ between the DOM (a tag is "a") and the AX tree ("link").
	js := fmt.Sprintf(`() => {
		const wantRole = %q, wantName = %q;
		const norm = s => (s || '').trim().replace(/\s+/g, ' ');
		let byName = null;
		for (const el of document.querySelectorAll('*')) {
			const n = norm(el.getAttribute('aria-label') || el.textContent || el.value || '');
			if (n !== wantName) continue;
			if (!byName) byName = el;
			const r = el.getAttribute('role') || el.tagName.toLowerCase();
			if (wantRole === '*' || r === wantRole) { el.setAttribute('data-ab-resolve', '1'); return true; }
		}
		if (byName) { byName.setAttribute('data-ab-resolve', '1'); return true; }
		return false;
	}`, role, name)

	res, err := t.Page.Eval(js)
	if err != nil {
		return nil, err
	}
	if res == nil || !res.Value.Bool() {
		return nil, fmt.Errorf("no element with role=%q name=%q", role, name)
	}
	el, err := t.Page.Element("[data-ab-resolve]")
	if err != nil {
		return nil, err
	}
	_, _ = t.Page.Eval("() => { const e = document.querySelector('[data-ab-resolve]'); if (e) e.removeAttribute('data-ab-resolve'); return true; }")
	return el, nil
}

// cdpHostPort extracts host:port from a ws:// or http:// CDP URL.
func cdpHostPort(raw string) (string, bool) {
	for _, scheme := range []string{"ws://", "wss://", "http://", "https://"} {
		if len(raw) > len(scheme) && raw[:len(scheme)] == scheme {
			rest := raw[len(scheme):]
			for i := 0; i < len(rest); i++ {
				if rest[i] == '/' {
					return rest[:i], true
				}
			}
			return rest, true
		}
	}
	return "", false
}
