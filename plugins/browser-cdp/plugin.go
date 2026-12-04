package browser

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	backoff "github.com/cenkalti/backoff/v7"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/cdp"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/launcher/flags"
	"github.com/go-rod/rod/lib/proto"
	"openwebhands/contracts"
)

var tabCounter int64

type popupAttachContextKey struct{}

// popupAttachContext exposes the operation context as a value for CDP calls,
// while its cancellation tree remains rooted in the long-lived browser context.
// Rod uses the same Browser context both for an attach request and for the Page
// it constructs, so passing a deadline context directly would poison that Page.
type popupAttachContext struct {
	context.Context
	mu      sync.RWMutex
	request context.Context
}

func (c *popupAttachContext) Value(key any) any {
	if _, ok := key.(popupAttachContextKey); ok {
		c.mu.RLock()
		defer c.mu.RUnlock()
		return c.request
	}
	return c.Context.Value(key)
}

func (c *popupAttachContext) clearRequest() {
	c.mu.Lock()
	c.request = nil
	c.mu.Unlock()
}

type requestContextCDPClient struct {
	rod.CDPClient
}

func (c *requestContextCDPClient) Call(ctx context.Context, sessionID, method string, params interface{}) ([]byte, error) {
	if request, ok := ctx.Value(popupAttachContextKey{}).(context.Context); ok && request != nil {
		ctx = request
	}
	return c.CDPClient.Call(ctx, sessionID, method, params)
}

// CDPBrowser implements contracts.Browser using go-rod over CDP. The
// connection is established lazily on first use, so the process starts (and
// serves tools/list) even before a browser is reachable.
type CDPBrowser struct {
	mu       sync.Mutex
	client   *rod.Browser
	tabs     []*CDPTab
	current  *CDPTab
	cdpURL   string
	headless bool
	mode     string
	proxy    string
	// profile is a persistent browser profile directory. It is how an agent works
	// inside a session a person already established, rather than being shut out of
	// it: the cookies, the storage and the logins are already there, so most checks
	// never appear in the first place.
	profile  string
	execPath string
	// launcher is the process we started, kept so it can be stopped. rod's
	// Browser.Close is not enough: it disposes a browser CONTEXT when one exists
	// and leaves the browser running, which is why browsers outlived the daemon,
	// never flushed their profiles, and piled up.
	launcher   *launcher.Launcher
	userAgent  string
	extraArgs  []string
	extensions []string
}

// CDPTab wraps rod.Page to implement contracts.Tab. Page is populated on
// first use (see Ensure).
type CDPTab struct {
	Page           *rod.Page // Exported for action plugins to access
	fallbackPage   *rod.Page
	id             string
	browser        *CDPBrowser
	isolated       bool
	contextBrowser *rod.Browser
	closed         bool

	// lastGen and lastURL remember what the page looked like at the last check,
	// so a caller can ask "did anything move?" for the price of one small
	// evaluation instead of a full re-scan of the page.
	lastGen int
	lastURL string
	genSeen bool

	// navURL is where this tab was last told to go. It is needed because some
	// documents do not become the page: Chrome renders a PDF out-of-band, leaving
	// the tab on about:blank with no URL of its own, so the only record that we
	// asked for a PDF is the request we made.
	navURL string

	// Watchdog buffers: what the page did, captured by the event layer.
	mu        sync.Mutex
	console   []contracts.ConsoleMessage
	network   []contracts.NetworkEvent
	dialogs   []contracts.Dialog
	maxEvents int

	popupMu            sync.Mutex
	popupWatchDone     chan struct{}
	popupWatchCancel   context.CancelFunc
	popupPendingTarget proto.TargetTargetID
	popupGeneration    uint64
	popupGraceWaited   bool
}

// NewCDPBrowser creates a new CDPBrowser instance.
func NewCDPBrowser(cdpURL string) *CDPBrowser {
	if cdpURL == "" {
		cdpURL = "ws://127.0.0.1:9222"
	}
	return &CDPBrowser{cdpURL: cdpURL}
}

// Launch records configuration. The connection is deferred, so startup never
// depends on a browser being up.
func (b *CDPBrowser) Launch(ctx context.Context, cfg contracts.LaunchConfig) error {
	if strings.Contains(strings.TrimSpace(cfg.Proxy), ",") {
		return fmt.Errorf("proxy pools are not supported; configure one fixed proxy")
	}
	b.headless = cfg.Headless
	b.profile = strings.TrimSpace(cfg.UserDataDir)
	b.execPath = strings.TrimSpace(cfg.ExecPath)
	b.mode = cfg.Mode
	b.proxy = strings.TrimSpace(cfg.Proxy)
	b.userAgent = cfg.UserAgent
	b.extraArgs = cfg.ExtraArgs
	b.extensions = cfg.Extensions
	return nil
}

// connect establishes the CDP connection if it is not already open.

// resolveControlURL turns a bare "ws://host:port" or "http://host:port" into the
// browser's real DevTools WebSocket endpoint by asking it. A URL that already
// carries the /devtools/browser/ path is returned untouched, and any failure
// returns the input unchanged so the caller reports the URL it was actually given.

// browserCandidates lists where a Chromium-family browser usually lives. Brave
// counts: it is Chromium and speaks the same protocol, so a machine that has
// Brave needs nothing installed.
func browserCandidates() []string {
	var out []string
	for _, env := range []string{"OPENWEBHANDS_BROWSER_BIN", "ROD_BROWSER_BIN", "CHROME_PATH"} {
		if v := os.Getenv(env); v != "" {
			out = append(out, v)
		}
	}
	home, _ := os.UserHomeDir()
	pf := os.Getenv("ProgramFiles")
	pf86 := os.Getenv("ProgramFiles(x86)")
	local := os.Getenv("LOCALAPPDATA")
	for _, p := range []string{
		"/usr/bin/chromium", "/usr/bin/chromium-browser", "/usr/local/bin/chromium",
		"/usr/bin/google-chrome", "/usr/bin/google-chrome-stable", "/usr/local/bin/google-chrome",
		"/snap/bin/chromium",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
		"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
		filepath.Join(pf, `Google\Chrome\Application\chrome.exe`),
		filepath.Join(pf86, `Google\Chrome\Application\chrome.exe`),
		filepath.Join(local, `Google\Chrome\Application\chrome.exe`),
		filepath.Join(pf, `BraveSoftware\Brave-Browser\Application\brave.exe`),
		filepath.Join(pf86, `BraveSoftware\Brave-Browser\Application\brave.exe`),
		filepath.Join(local, `BraveSoftware\Brave-Browser\Application\brave.exe`),
		filepath.Join(pf, `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(pf86, `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(home, `Applications/Google Chrome.app/Contents/MacOS/Google Chrome`),
	} {
		if p != "" {
			out = append(out, p)
		}
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		if matches, err := filepath.Glob(filepath.Join(appData, "rod", "browser", "*", "chrome.exe")); err == nil {
			out = append(out, matches...)
		}
	}
	return out
}

// findBrowser returns the first installed browser, or "" to let rod fetch one.
func findBrowser() string {
	for _, p := range browserCandidates() {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func resolveControlURL(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" || strings.Contains(u, "/devtools/browser/") {
		return u
	}
	base := u
	if !strings.Contains(base, "://") {
		base = "http://" + base
	}
	base = strings.TrimSuffix(base, "/")
	base = strings.Replace(base, "wss://", "https://", 1)
	base = strings.Replace(base, "ws://", "http://", 1)

	req, err := http.NewRequest(http.MethodGet, base+"/json/version", nil)
	if err != nil {
		return u
	}
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return u
	}
	defer resp.Body.Close()

	var v struct {
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil || v.WebSocketDebuggerURL == "" {
		return u
	}
	return v.WebSocketDebuggerURL
}

func connectRodBrowser(ctx context.Context, controlURL string) (*rod.Browser, error) {
	transport, err := cdp.StartWithURL(ctx, controlURL, nil)
	if err != nil {
		return nil, err
	}
	// Supplying a client skips Rod's own connection step; clear its default URL
	// so Connect initializes events without trying to open a second transport.
	client := rod.New().ControlURL("").Client(&requestContextCDPClient{CDPClient: transport})
	if err := client.Connect(); err != nil {
		return nil, err
	}
	return client, nil
}

func (b *CDPBrowser) connect(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.client != nil {
		return nil
	}
	if b.mode == "launch" {
		leakless := os.Getenv("ROD_LEAKLESS") == "true"
		l := launcher.New().Leakless(leakless).Headless(b.headless)
		if !b.headless {
			l = l.Delete(flags.Flag("no-startup-window"))
		}

		// Use a browser that is already installed, and only fetch one when there
		// is none. Downloading ~150 MB to replace a browser the machine already
		// has is slow, and on a small machine it can exhaust memory before it
		// finishes — the fetch buffers the archive in RAM.
		// A configured binary wins over the search. ExecPath was a contract field
		// that nothing read, so setting it did nothing at all.
		if b.execPath != "" {
			l = l.Bin(b.execPath)
		} else if bin := findBrowser(); bin != "" {
			l = l.Bin(bin)
		}

		if b.proxy != "" {
			l = l.Proxy(b.proxy)
		}
		// A real profile, not a fresh one. This is the difference between an agent
		// that meets a sign-in wall on every run and one that starts already signed
		// in as the person it is working for.
		if b.profile != "" {
			l = l.UserDataDir(b.profile)
		}
		if len(b.extensions) > 0 {
			// Chrome loads only the extensions it is told about, so both flags are
			// needed: one names what to load, the other stops everything else.
			list := strings.Join(b.extensions, ",")
			l = l.Set(flags.Flag("load-extension"), list)
			l = l.Set(flags.Flag("disable-extensions-except"), list)
		}
		for _, a := range b.extraArgs {
			name := strings.TrimLeft(a, "-")
			if i := strings.Index(name, "="); i >= 0 {
				l = l.Set(flags.Flag(name[:i]), name[i+1:])
			} else {
				l = l.Set(flags.Flag(name))
			}
		}
		b.launcher = l
		url, err := l.Launch()
		if err != nil {
			return fmt.Errorf("launching browser: %w", err)
		}
		client, err := connectRodBrowser(ctx, url)
		if err != nil {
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
		return fmt.Errorf("no browser is listening at %s — start Chrome or Brave with --remote-debugging-port=%s: %w",
			hostPort, strings.TrimPrefix(hostPort, "127.0.0.1:"), err)
	}
	conn.Close()

	// A fixed CDP URL cannot name the browser's WebSocket endpoint, because its
	// path carries a UUID regenerated on every launch. So the shape everyone
	// writes down — "ws://host:port", which is exactly what this project's own
	// config.yaml and Dockerfile document — has to be resolved by asking the
	// browser for its endpoint. Without this, the documented value cannot connect.
	control := resolveControlURL(b.cdpURL)

	client, err := connectRodBrowser(ctx, control)
	if err != nil {
		return fmt.Errorf("failed to connect to CDP server at %s: %w", control, err)
	}
	b.client = client
	return nil
}

// NewTab creates a lazily-initialised tab and makes it current.
func (b *CDPBrowser) NewTab(ctx context.Context) (contracts.Tab, error) {
	return b.newTab(false)
}

// NewIsolatedTab creates a tab in its own incognito browser context. HTTP
// tenants use this so cookies and storage cannot cross tenant boundaries.
func (b *CDPBrowser) NewIsolatedTab(ctx context.Context) (contracts.Tab, error) {
	return b.newTab(true)
}

func (b *CDPBrowser) newTab(isolated bool) (contracts.Tab, error) {
	id := atomic.AddInt64(&tabCounter, 1)
	t := &CDPTab{id: fmt.Sprintf("tab-%d", id), browser: b, maxEvents: 500, isolated: isolated}
	b.mu.Lock()
	b.tabs = append(b.tabs, t)
	b.current = t
	b.mu.Unlock()
	return t, nil
}

// OpenTab is an alias for NewTab.
func (b *CDPBrowser) OpenTab(ctx context.Context) (contracts.Tab, error) {
	return b.NewTab(ctx)
}

// Tabs returns all open tabs.
func (b *CDPBrowser) Tabs(ctx context.Context) ([]contracts.Tab, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]contracts.Tab, 0, len(b.tabs))
	for _, t := range b.tabs {
		out = append(out, t)
	}
	return out, nil
}

// CurrentTab returns the active tab.
func (b *CDPBrowser) CurrentTab(ctx context.Context) (contracts.Tab, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.current == nil {
		return nil, fmt.Errorf("no open tab")
	}
	return b.current, nil
}

// SwitchTab makes the tab with the given id current.
func (b *CDPBrowser) SwitchTab(ctx context.Context, id string) error {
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
func (b *CDPBrowser) CloseTab(ctx context.Context, id string) error {
	b.mu.Lock()
	for i, t := range b.tabs {
		if t.id == id {
			b.tabs = append(b.tabs[:i], b.tabs[i+1:]...)
			if b.current == t {
				if len(b.tabs) > 0 {
					b.current = b.tabs[len(b.tabs)-1]
				} else {
					b.current = nil
				}
			}
			b.mu.Unlock()
			return t.Close(ctx)
		}
	}
	b.mu.Unlock()
	return fmt.Errorf("no tab with id %q", id)
}

// SendCDP is intentionally not implemented at this layer; use the high-level
// Browser/Tab API or go-rod directly.
func (b *CDPBrowser) SendCDP(ctx context.Context, tab contracts.Tab, method string, params any) (any, error) {
	return nil, fmt.Errorf("SendCDP is not implemented; use the high-level Browser/Tab API")
}

// GetCookies returns all cookies visible to the browser.
func (b *CDPBrowser) GetCookies(ctx context.Context) ([]contracts.Cookie, error) {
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
func (b *CDPBrowser) SetCookies(ctx context.Context, cookies []contracts.Cookie) error {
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

// Close releases isolated contexts created by this driver. It shuts down Chrome
// only when this process launched it; an attached user's browser stays open.
func (b *CDPBrowser) Close(ctx context.Context) error {
	b.mu.Lock()
	client := b.client
	launched := b.mode == "launch"
	tabs := append([]*CDPTab(nil), b.tabs...)
	b.client, b.tabs, b.current = nil, nil, nil
	b.mu.Unlock()

	for _, tab := range tabs {
		if tab.isolated {
			_ = tab.Close(ctx)
		} else {
			tab.cancelLatePopupWatch()
		}
	}
	if client != nil && launched {
		// Graceful first: this is what lets Chrome write its profile out.
		_ = client.Close()
	}
	if b.launcher != nil {
		// Then make sure it is actually gone. rod's Browser.Close only disposes a
		// browser context when one exists, so on its own it left the browser
		// running — measured: 16 chrome processes while the daemon ran, 15 still
		// alive after it exited. A profile only persists if the browser that owns
		// it is allowed to finish.
		//
		// Kill, not Cleanup: Cleanup also deletes the user-data-dir, which is
		// exactly what a persistent profile exists to keep.
		b.launcher.Kill()
		b.launcher = nil
	}
	return nil
}

// ---- Tab ----

// Ensure connects (if needed) and opens the page on first use.
// WaitIdle blocks until the page has stopped loading and settled, and WaitLoad until
// it has finished loading. Both exist so a caller can wait for a page without holding
// the driver's page type, and both treat a timeout as settled rather than failed: a
// real page keeps loading forever, and the document arriving is what was wanted.
func (t *CDPTab) WaitIdle(ctx context.Context) error {
	return t.Page.Context(ctx).WaitIdle(defaultActionTimeout)
}

func (t *CDPTab) WaitLoad(ctx context.Context, timeout time.Duration) error {
	lctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	_ = t.Page.Context(lctx).WaitLoad()
	return nil
}

func newIsolatedBrowserContext(browser *rod.Browser) (*rod.Browser, error) {
	result, err := (proto.TargetCreateBrowserContext{DisposeOnDetach: true}).Call(browser)
	if err != nil {
		return nil, err
	}
	if result == nil || result.BrowserContextID == "" {
		return nil, fmt.Errorf("browser returned an empty isolated context id")
	}
	contextBrowser := *browser
	contextBrowser.BrowserContextID = result.BrowserContextID
	return &contextBrowser, nil
}

func (t *CDPTab) cancelLatePopupWatch() {
	t.popupMu.Lock()
	cancel := t.popupWatchCancel
	t.popupGeneration++
	t.popupWatchCancel = nil
	t.popupWatchDone = nil
	t.popupPendingTarget = ""
	t.popupGraceWaited = false
	t.popupMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func isPopupCandidate(info *proto.TargetTargetInfo, contextID proto.BrowserBrowserContextID, openerID proto.TargetTargetID, seen map[string]bool) bool {
	return info != nil && info.Type == proto.TargetTargetInfoTypePage &&
		info.BrowserContextID == contextID && info.OpenerID != "" && info.OpenerID == openerID &&
		!seen[string(info.TargetID)]
}

func (t *CDPTab) startLatePopupWatch(client *rod.Browser, contextID proto.BrowserBrowserContextID, openerID proto.TargetTargetID, before []string) {
	if client == nil || openerID == "" {
		return
	}
	watchCtx, cancel := context.WithTimeout(context.Background(), latePopupWatchTimeout)
	done := make(chan struct{})
	seen := make(map[string]bool, len(before))
	for _, id := range before {
		seen[id] = true
	}
	t.popupMu.Lock()
	if t.popupWatchCancel != nil {
		t.popupWatchCancel()
	}
	t.popupGeneration++
	generation := t.popupGeneration
	t.popupWatchDone = done
	t.popupWatchCancel = cancel
	t.popupPendingTarget = ""
	t.popupGraceWaited = false
	t.popupMu.Unlock()

	go func() {
		defer close(done)
		defer cancel()
		defer func() {
			t.popupMu.Lock()
			if t.popupGeneration == generation {
				t.popupWatchCancel = nil
				t.popupWatchDone = nil
			}
			t.popupMu.Unlock()
		}()

		// This bounded watcher outlives the click briefly so a delayed window.open
		// can be adopted on the next request instead of holding the click open.
		watchClient := client.Context(watchCtx)
		events := watchClient.Event()
		remember := func(info *proto.TargetTargetInfo) bool {
			if !isPopupCandidate(info, contextID, openerID, seen) {
				return false
			}
			t.browser.mu.Lock()
			closed := t.closed
			t.browser.mu.Unlock()
			if closed {
				return true
			}
			t.popupMu.Lock()
			if t.popupGeneration == generation && t.popupPendingTarget == "" {
				t.popupPendingTarget = info.TargetID
				if t.popupWatchCancel != nil {
					t.popupWatchCancel()
				}
			}
			t.popupMu.Unlock()
			return true
		}
		if targets, err := (proto.TargetGetTargets{}).Call(watchClient); err == nil {
			for _, info := range targets.TargetInfos {
				if remember(info) {
					return
				}
			}
		}
		for {
			select {
			case <-watchCtx.Done():
				return
			case message, ok := <-events:
				if !ok {
					return
				}
				var created proto.TargetTargetCreated
				if message.Load(&created) && remember(created.TargetInfo) {
					return
				}
			}
		}
	}()
}

func (t *CDPTab) takePendingPopup(ctx context.Context) (proto.TargetTargetID, error) {
	t.popupMu.Lock()
	done := t.popupWatchDone
	wait := done != nil && !t.popupGraceWaited
	if wait {
		t.popupGraceWaited = true
	}
	target := t.popupPendingTarget
	if target != "" {
		t.popupPendingTarget = ""
	}
	t.popupMu.Unlock()
	if target != "" || !wait {
		return target, nil
	}
	timer := time.NewTimer(latePopupAdoptionGrace)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-done:
	case <-timer.C:
	}
	t.popupMu.Lock()
	target = t.popupPendingTarget
	if target != "" {
		t.popupPendingTarget = ""
	}
	t.popupMu.Unlock()
	return target, nil
}

func (t *CDPTab) attachPopup(ctx context.Context, targetID proto.TargetTargetID) (*rod.Page, error) {
	t.browser.mu.Lock()
	if t.closed {
		t.browser.mu.Unlock()
		return nil, fmt.Errorf("tab is closed")
	}
	pageBrowser := t.browser.client
	if t.isolated {
		pageBrowser = t.contextBrowser
	}
	t.browser.mu.Unlock()
	if pageBrowser == nil {
		return nil, fmt.Errorf("browser is not connected")
	}
	// Rod derives both the attach call and Page lifetime from Browser.GetContext.
	// This wrapper routes CDP calls through ctx but keeps Done rooted in the
	// browser context; clear the request value before handing the Page back.
	attachCtx := &popupAttachContext{Context: pageBrowser.GetContext(), request: ctx}
	defer attachCtx.clearRequest()
	return pageBrowser.Context(attachCtx).PageFromTarget(targetID)
}

func (t *CDPTab) popupTargetExists(ctx context.Context, targetID proto.TargetTargetID) (bool, error) {
	t.browser.mu.Lock()
	client := t.browser.client
	t.browser.mu.Unlock()
	if client == nil {
		return false, fmt.Errorf("browser is not connected")
	}
	targets, err := (proto.TargetGetTargets{}).Call(client.Context(ctx))
	if err != nil {
		return false, err
	}
	for _, target := range targets.TargetInfos {
		if target.TargetID == targetID {
			return true, nil
		}
	}
	return false, nil
}

func (t *CDPTab) adoptPendingPopup(ctx context.Context) error {
	targetID, err := t.takePendingPopup(ctx)
	if err != nil || targetID == "" {
		return err
	}
	page, err := t.attachPopup(ctx, targetID)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if exists, checkErr := t.popupTargetExists(ctx, targetID); checkErr == nil && !exists {
			// The popup may have closed between discovery and attachment. Keep the
			// original page active instead of failing the caller's unrelated action.
			return nil
		}
		return fmt.Errorf("adopting popup target: %w", err)
	}
	t.browser.mu.Lock()
	if t.closed {
		t.browser.mu.Unlock()
		_ = page.Close()
		return fmt.Errorf("tab is closed")
	}
	t.fallbackPage = t.Page
	t.Page = page
	t.browser.mu.Unlock()
	t.mu.Lock()
	t.genSeen = false
	t.mu.Unlock()
	t.startWatchers()
	return nil
}

func (t *CDPTab) restoreClosedPopup(ctx context.Context) error {
	t.browser.mu.Lock()
	page, fallback := t.Page, t.fallbackPage
	closed := t.closed
	t.browser.mu.Unlock()
	if closed || page == nil || fallback == nil {
		return nil
	}

	stale := page.GetContext().Err() != nil
	if !stale {
		exists, err := t.popupTargetExists(ctx, page.TargetID)
		if err != nil {
			return err
		}
		stale = !exists
	}
	if !stale {
		return nil
	}

	restored := false
	t.browser.mu.Lock()
	if t.Page == page && t.fallbackPage == fallback {
		if fallback.GetContext().Err() == nil {
			t.Page = fallback
		} else {
			t.Page = nil
		}
		t.fallbackPage = nil
		restored = true
	}
	t.browser.mu.Unlock()
	if restored {
		t.mu.Lock()
		t.genSeen = false
		t.mu.Unlock()
	}
	return nil
}

// LatePopupPending reports whether the bounded watcher is still checking for a
// window opened asynchronously by the last click.
func (t *CDPTab) LatePopupPending() bool {
	t.popupMu.Lock()
	defer t.popupMu.Unlock()
	return t.popupWatchDone != nil || t.popupPendingTarget != ""
}

func (t *CDPTab) Ensure(ctx context.Context) error {
	if t.browser == nil {
		return fmt.Errorf("tab has no browser")
	}
	if err := t.restoreClosedPopup(ctx); err != nil {
		return err
	}
	if err := t.adoptPendingPopup(ctx); err != nil {
		return err
	}
	if err := t.restoreClosedPopup(ctx); err != nil {
		return err
	}
	t.browser.mu.Lock()
	closed, pageExists := t.closed, t.Page != nil
	t.browser.mu.Unlock()
	if closed {
		return fmt.Errorf("tab is closed")
	}
	if pageExists {
		return nil
	}
	if err := t.browser.connect(ctx); err != nil {
		return err
	}
	t.browser.mu.Lock()
	defer t.browser.mu.Unlock()
	if t.closed {
		return fmt.Errorf("tab is closed")
	}
	if t.Page != nil {
		return nil
	}
	var page *rod.Page
	var err error
	if t.isolated {
		contextBrowser, contextErr := newIsolatedBrowserContext(t.browser.client)
		if contextErr != nil {
			return contextErr
		}
		page, err = contextBrowser.Page(proto.TargetCreateTarget{URL: "about:blank"})
		if err != nil {
			_ = contextBrowser.Close()
			return err
		}
		t.contextBrowser = contextBrowser
	} else {
		page, err = t.browser.client.Page(proto.TargetCreateTarget{URL: "about:blank"})
	}
	if err != nil {
		return err
	}
	// Deliberately NO page.Timeout() here. rod's Timeout sets an ABSOLUTE deadline
	// from the moment it is called, so a page created with one expires for good
	// after that interval — and every later call on the tab then fails instantly
	// with "context deadline exceeded". A long-lived daemon died 30 seconds after
	// it started. The bound is applied per call instead, by bounded().
	t.Page = page
	t.applyUserAgent()
	t.installChangeWatch()
	t.startWatchers()
	return nil
}

func (t *CDPTab) ID() string { return t.id }

// Navigate navigates to the given URL.
func (t *CDPTab) Navigate(ctx context.Context, url string) error {
	t.navURL = url
	if err := t.Ensure(ctx); err != nil {
		return err
	}

	// Wait for the document, not for the page to finish loading.
	//
	// rod's Navigate waits for the load event, which on a heavy page means waiting
	// for every advert, tracker and beacon to go quiet — and some never do. That is
	// how a navigation becomes a hang: three sites in the breadth sweep died at
	// exactly the caller's limit, having loaded perfectly well seconds earlier.
	//
	// So: bound the wait, and if the document actually arrived, the navigation
	// succeeded and simply did not stop loading. Reporting that as an error turns a
	// usable page into a failure, which is the worse of the two mistakes.
	bctx, cancel := context.WithTimeout(ctx, defaultNavTimeout)
	defer cancel()

	err := t.Page.Context(bctx).Navigate(url)
	if err == nil {
		return nil
	}
	if got, uerr := t.URL(ctx); uerr == nil && strings.HasPrefix(got, "http") && got != "about:blank" {
		return nil
	}
	return err
}

// URL returns the current page URL.
func (t *CDPTab) URL(ctx context.Context) (string, error) {
	if err := t.Ensure(ctx); err != nil {
		return "", err
	}
	t.browser.mu.Lock()
	client := t.browser.client
	page := t.Page
	t.browser.mu.Unlock()
	info, err := targetInfo(ctx, client, page.TargetID)
	if err != nil {
		return "", err
	}
	return info.URL, nil
}

func targetInfo(ctx context.Context, client *rod.Browser, targetID proto.TargetTargetID) (*proto.TargetTargetInfo, error) {
	if client == nil {
		return nil, fmt.Errorf("browser is not connected")
	}
	result, err := (proto.TargetGetTargetInfo{TargetID: targetID}).Call(client.Context(ctx))
	if err != nil {
		return nil, err
	}
	if result == nil || result.TargetInfo == nil {
		return nil, fmt.Errorf("browser returned no information for target %s", targetID)
	}
	return result.TargetInfo, nil
}

// Eval runs a JavaScript expression and returns its value as a string.
// EvalAsync runs JavaScript that returns a promise and waits for it. It exists for
// the things that must happen *in the page*: an in-page request carries the
// session's cookies and origin, which a request made from here would not.
func (t *CDPTab) EvalAsync(ctx context.Context, js string) (string, error) {
	if err := t.Ensure(ctx); err != nil {
		return "", err
	}
	bctx, cancel := context.WithTimeout(ctx, defaultActionTimeout)
	defer cancel()
	res, err := t.Page.Context(bctx).Evaluate(&rod.EvalOptions{
		JS:           asJSFunc(js),
		ByValue:      true,
		AwaitPromise: true,
	})
	if err != nil {
		return "", err
	}
	if res == nil {
		return "", nil
	}
	return res.Value.Str(), nil
}

func (t *CDPTab) Eval(ctx context.Context, js string) (string, error) {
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
// CallCDP runs one raw CDP command. It is the narrow capability the mapper needs
// beyond contracts.Tab — a snapshot or an AX tree is a command, not a page verb —
// and it is what lets the same mapper drive a launched browser and the one the
// person already has open.
func (t *CDPTab) CallCDP(ctx context.Context, method string, params map[string]any) (json.RawMessage, error) {
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	return t.Page.Context(ctx).Call(ctx, string(t.Page.SessionID), method, params)
}

// NativeMarkdown asks the browser engine to render the page as Markdown (CDP's
// LP domain). It lives on the driver because it is a driver capability, not
// something every driver has; the mapper asks for it through an optional
// interface and falls back to rendered text when it is absent.
func (t *CDPTab) NativeMarkdown(ctx context.Context) (string, bool) {
	if err := t.Ensure(ctx); err != nil {
		return "", false
	}
	raw, err := t.Page.Context(ctx).Call(ctx, string(t.Page.SessionID), "LP.getMarkdown", map[string]any{})
	if err != nil {
		return "", false
	}
	var s string
	if json.Unmarshal(raw, &s) == nil && s != "" {
		return s, true
	}
	return "", false
}

// Title is the document title, from the page rod already holds.
func (t *CDPTab) Title(ctx context.Context) (string, error) {
	if err := t.Ensure(ctx); err != nil {
		return "", err
	}
	info, err := t.Page.Info()
	if err != nil || info == nil {
		return "", err
	}
	return info.Title, nil
}

func (t *CDPTab) Close(ctx context.Context) error {
	var page *rod.Page
	var contextBrowser *rod.Browser
	if t.browser != nil {
		t.browser.mu.Lock()
		page = t.Page
		contextBrowser = t.contextBrowser
		t.Page = nil
		t.fallbackPage = nil
		t.contextBrowser = nil
		t.closed = true
		t.browser.mu.Unlock()
	} else {
		page = t.Page
		t.Page = nil
	}
	t.cancelLatePopupWatch()
	var closeErr error
	if page != nil {
		closeErr = page.Close()
	}
	if contextBrowser != nil {
		if err := contextBrowser.Close(); closeErr == nil {
			closeErr = err
		}
	}
	return closeErr
}

// Back navigates to the previous page in history.
func (t *CDPTab) Back(ctx context.Context) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	return t.Page.NavigateBack()
}

// Forward navigates to the next page in history.
func (t *CDPTab) Forward(ctx context.Context) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	return t.Page.NavigateForward()
}

// Reload reloads the current page.
func (t *CDPTab) Reload(ctx context.Context) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	return t.Page.Reload()
}

// WaitFor blocks until `condition` (a JS expression) is truthy or the timeout
// elapses.
func (t *CDPTab) WaitFor(ctx context.Context, condition string, timeout time.Duration) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return t.Page.Context(ctx).Timeout(timeout).Wait(&rod.EvalOptions{JS: asJSFunc(condition), ByValue: true})
}

// Screenshot captures the page as PNG bytes (the whole page if fullPage).

// --- visual grounding -------------------------------------------------------
//
// The outline carries what structure can say; an image carries what it cannot —
// canvas, maps, charts, and where things sit relative to each other. This draws
// the same handles the outline uses over the picture, so a vision model and the
// text description name the same elements.

// digitGlyphs is a 3x5 bitmap font, enough for the numeric handles this draws.
// A font package would add weight to a binary whose whole point is that it is one
// small file, and nothing here needs more than ten digits.
var digitGlyphs = map[rune][5]uint8{
	'0': {0b111, 0b101, 0b101, 0b101, 0b111},
	'1': {0b010, 0b110, 0b010, 0b010, 0b111},
	'2': {0b111, 0b001, 0b111, 0b100, 0b111},
	'3': {0b111, 0b001, 0b111, 0b001, 0b111},
	'4': {0b101, 0b101, 0b111, 0b001, 0b001},
	'5': {0b111, 0b100, 0b111, 0b001, 0b111},
	'6': {0b111, 0b100, 0b111, 0b101, 0b111},
	'7': {0b111, 0b001, 0b001, 0b001, 0b001},
	'8': {0b111, 0b101, 0b111, 0b101, 0b111},
	'9': {0b111, 0b101, 0b111, 0b001, 0b111},
	'-': {0b000, 0b000, 0b111, 0b000, 0b000},
	'?': {0b111, 0b001, 0b011, 0b000, 0b010},
}

func textWidth(s string, scale int) int {
	if s == "" {
		return 0
	}
	return (len([]rune(s))*4 - 1) * scale
}

func drawText(dst *image.RGBA, x, y int, s string, scale int, c color.RGBA) {
	cx := x
	for _, r := range s {
		g, ok := digitGlyphs[r]
		if !ok {
			cx += 4 * scale
			continue
		}
		for row := 0; row < 5; row++ {
			for col := 0; col < 3; col++ {
				if g[row]&(1<<uint(2-col)) == 0 {
					continue
				}
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						px, py := cx+col*scale+dx, y+row*scale+dy
						if image.Pt(px, py).In(dst.Bounds()) {
							dst.SetRGBA(px, py, c)
						}
					}
				}
			}
		}
		cx += 4 * scale
	}
}

func fillRect(dst *image.RGBA, x, y, w, h int, c color.RGBA) {
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			if image.Pt(px, py).In(dst.Bounds()) {
				dst.SetRGBA(px, py, c)
			}
		}
	}
}

func strokeRect(dst *image.RGBA, x, y, w, h, t int, c color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	fillRect(dst, x, y, w, t, c)
	fillRect(dst, x, y+h-t, w, t, c)
	fillRect(dst, x, y, t, h, c)
	fillRect(dst, x+w-t, y, t, h, c)
}

// See captures the page with each named element outlined and labelled.
func (t *CDPTab) See(ctx context.Context, marks []contracts.Grounding, fullPage bool) ([]byte, error) {
	type placed struct {
		x, y, w, h int
		label      string
	}
	var found []placed

	// The screenshot is in device pixels; getBoundingClientRect is in CSS pixels.
	dpr := 1.0
	if v, err := t.Eval(ctx, "window.devicePixelRatio || 1"); err == nil {
		if f, e := strconv.ParseFloat(strings.TrimSpace(v), 64); e == nil && f > 0 {
			dpr = f
		}
	}

	for _, m := range marks {
		el, err := t.resolveRod(ctx, m.Identifier)
		if err != nil {
			continue // a mark that cannot be placed is simply not drawn
		}
		res, err := el.Eval(`() => {
			const r = this.getBoundingClientRect();
			return [r.left, r.top, r.width, r.height].join(',');
		}`)
		if err != nil || res == nil {
			continue
		}
		parts := strings.Split(res.Value.Str(), ",")
		if len(parts) != 4 {
			continue
		}
		var f [4]float64
		bad := false
		for i := range parts {
			v, e := strconv.ParseFloat(parts[i], 64)
			if e != nil {
				bad = true
				break
			}
			f[i] = v
		}
		if bad {
			continue
		}
		found = append(found, placed{
			x:     int(f[0] * dpr),
			y:     int(f[1] * dpr),
			w:     int(f[2] * dpr),
			h:     int(f[3] * dpr),
			label: m.Label,
		})
	}

	raw, err := t.Screenshot(ctx, fullPage)
	if err != nil {
		return nil, err
	}
	src, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), src, image.Point{}, draw.Src)

	box := color.RGBA{0xE5, 0x39, 0x35, 0xFF}
	tag := color.RGBA{0x0B, 0x0B, 0x0B, 0xFF}
	txt := color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	const scale = 2
	const minBox = 6 // a stroke on a smaller box than this is just noise
	// Only boxes with room for a readable label get one. A dense navigation has
	// hundreds of small links; labelling each produces a wall of overlapping
	// numbers that hides the page and grounds nothing. Small boxes keep their
	// outline — the layout is still visible — and the text legend still names them.
	const minLabel = 18

	var taken []image.Rectangle
	free := func(r image.Rectangle) bool {
		for _, t := range taken {
			if r.Overlaps(t) {
				return false
			}
		}
		return true
	}

	for _, p := range found {
		if p.w < minBox || p.h < minBox {
			continue
		}
		strokeRect(dst, p.x, p.y, p.w, p.h, 2, box)

		if p.w < minLabel || p.h < minLabel {
			continue
		}

		lw := textWidth(p.label, scale) + 6
		lh := 5*scale + 6

		// Try above the box, then inside its top-left, then below. A label that
		// lands on another label makes both unreadable, which is worse than no
		// label at all — and on a page with a hundred and fifty of them that is
		// exactly what happened. A box that can carry no label keeps its outline,
		// and the text legend still names it.
		for _, c := range []image.Point{
			{p.x, p.y - lh},
			{p.x + 2, p.y + 2},
			{p.x, p.y + p.h},
		} {
			r := image.Rect(c.X, c.Y, c.X+lw, c.Y+lh)
			if r.Min.X < 0 || r.Min.Y < 0 || !r.In(dst.Bounds()) || !free(r) {
				continue
			}
			fillRect(dst, c.X, c.Y, lw, lh, tag)
			drawText(dst, c.X+3, c.Y+3, p.label, scale, txt)
			taken = append(taken, r)
			break
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (t *CDPTab) Screenshot(ctx context.Context, fullPage bool) ([]byte, error) {
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	return t.Page.Context(ctx).Screenshot(fullPage, nil)
}

// PDF renders the page to PDF bytes.
func (t *CDPTab) PDF(ctx context.Context, opts contracts.PDFOptions) ([]byte, error) {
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
func (t *CDPTab) Emulate(ctx context.Context, e contracts.Emulation) error {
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
	// One call for every media feature. The protocol replaces the whole set each
	// time, so asking for colour-scheme and reduced-motion separately would leave
	// only whichever was sent last.
	features := []*proto.EmulationMediaFeature{}
	if e.ColorScheme != "" {
		features = append(features, &proto.EmulationMediaFeature{Name: "prefers-color-scheme", Value: e.ColorScheme})
	}
	for name, value := range e.MediaFeatures {
		features = append(features, &proto.EmulationMediaFeature{Name: name, Value: value})
	}
	if len(features) > 0 {
		if err := (proto.EmulationSetEmulatedMedia{Features: features}).Call(p); err != nil {
			return err
		}
	}
	if e.CPUThrottle > 0 {
		if err := (proto.EmulationSetCPUThrottlingRate{Rate: e.CPUThrottle}).Call(p); err != nil {
			return err
		}
	}
	if e.Offline || e.NetworkLatencyMS > 0 || e.DownloadKbps > 0 || e.UploadKbps > 0 {
		// Bytes per second, which is what the protocol wants and not what a person
		// says. Kilobits is the unit on every connection a person has heard of.
		if err := (proto.NetworkEmulateNetworkConditions{
			Offline:            e.Offline,
			Latency:            float64(e.NetworkLatencyMS),
			DownloadThroughput: float64(e.DownloadKbps) * 1024 / 8,
			UploadThroughput:   float64(e.UploadKbps) * 1024 / 8,
		}).Call(p); err != nil {
			return err
		}
	}
	return nil
}

// jsonLiteral renders a Go string as a JSON string literal, so it can be embedded
// in a script without a quote or a newline in it breaking out.
func jsonLiteral(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `""`
	}
	return string(b)
}

// webmcpProbe finds the tool list, whichever shape the page implements.
//
// The API is still moving, so this asks for every name it has been given rather
// than assuming one. A page that exposes nothing returns an empty list, which is
// the honest answer — not an error.
const webmcpProbe = `(async () => {
  const mc = navigator.modelContext;
  if (!mc) return JSON.stringify({found: false, reason: "no navigator.modelContext"});
  let tools = null;
  try {
    if (typeof mc.getTools === "function") tools = await mc.getTools();
    else if (typeof mc.listTools === "function") tools = await mc.listTools();
    else if (Array.isArray(mc.tools)) tools = mc.tools;
  } catch (e) { return JSON.stringify({found: false, reason: String(e)}); }
  if (!tools) return JSON.stringify({found: false, reason: "modelContext exposes no tool list"});
  const arr = Array.isArray(tools) ? tools : (tools.tools || []);
  return JSON.stringify({found: true, tools: arr.map(t => ({
    name: t.name || "",
    description: t.description || "",
    inputSchema: t.inputSchema || t.input_schema || t.parameters || null
  }))});
})()`

// WebMCPTools lists the tools the page exposes to agents.
func (t *CDPTab) WebMCPTools(ctx context.Context) ([]contracts.WebMCPTool, error) {
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	raw, err := t.Eval(ctx, webmcpProbe)
	if err != nil {
		return nil, err
	}
	var probe struct {
		Found  bool   `json:"found"`
		Reason string `json:"reason"`
		Tools  []struct {
			Name        string          `json:"name"`
			Description string          `json:"description"`
			Schema      json.RawMessage `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal([]byte(raw), &probe); err != nil {
		return nil, fmt.Errorf("reading the page's tool list: %w", err)
	}
	if !probe.Found {
		return nil, nil
	}
	out := make([]contracts.WebMCPTool, 0, len(probe.Tools))
	for _, tl := range probe.Tools {
		if tl.Name == "" {
			continue
		}
		out = append(out, contracts.WebMCPTool{Name: tl.Name, Description: tl.Description, Schema: string(tl.Schema)})
	}
	return out, nil
}

// WebMCPCall invokes one of the page's own tools.
func (t *CDPTab) WebMCPCall(ctx context.Context, name string, args map[string]any) (string, error) {
	if err := t.Ensure(ctx); err != nil {
		return "", err
	}
	if name == "" {
		return "", fmt.Errorf("a tool name is required")
	}
	payload, err := json.Marshal(args)
	if err != nil {
		return "", fmt.Errorf("arguments are not JSON: %w", err)
	}
	// The name and the arguments are embedded as JSON, so a quote or a newline in
	// either cannot break out of the script.
	script := fmt.Sprintf(`(async () => {
  const mc = navigator.modelContext;
  if (!mc) return "no navigator.modelContext on this page";
  const name = %s;
  const args = %s;
  try {
    let r;
    if (typeof mc.callTool === "function") r = await mc.callTool({name: name, arguments: args});
    else if (typeof mc.executeTool === "function") r = await mc.executeTool(name, args);
    else if (typeof mc.invokeTool === "function") r = await mc.invokeTool({name: name, arguments: args});
    else return "the page's modelContext cannot be called: no callTool, executeTool or invokeTool";
    return typeof r === "string" ? r : JSON.stringify(r);
  } catch (e) { return "the tool failed: " + String(e); }
})()`, jsonLiteral(name), string(payload))
	return t.Eval(ctx, script)
}

// BlockURLs blocks requests whose URL matches any of the given patterns.
func (t *CDPTab) BlockURLs(ctx context.Context, patterns []string) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	return proto.NetworkSetBlockedURLs{Urls: patterns}.Call(t.Page)
}

// Console returns the console messages captured so far.
func (t *CDPTab) Console() []contracts.ConsoleMessage {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]contracts.ConsoleMessage, len(t.console))
	copy(out, t.console)
	return out
}

// Network returns the network requests observed so far.
func (t *CDPTab) Network() []contracts.NetworkEvent {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]contracts.NetworkEvent, len(t.network))
	copy(out, t.network)
	return out
}

// Dialogs returns the JavaScript dialogs seen so far.
func (t *CDPTab) Dialogs() []contracts.Dialog {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]contracts.Dialog, len(t.dialogs))
	copy(out, t.dialogs)
	return out
}

// ClearEvents empties the console, network and dialog buffers.
func (t *CDPTab) ClearEvents() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.console = nil
	t.network = nil
	t.dialogs = nil
}

// applyUserAgent overrides the user agent over CDP, which works in attach mode
// too (a launch flag would not).
//
// It sets the language and the client hints as well, and that is the part that
// matters. Overriding the user-agent string alone leaves Sec-CH-UA still
// advertising HeadlessChrome and Accept-Language still absent — and header-level
// signals alone accounted for 75% of the blocks a headless Chromium met in a
// 2026 measurement study of ten thousand sites. A server that reads the headers
// otherwise sees a browser claiming to be Chrome in one field and admitting
// something else in the next, which is a louder signal than either alone.
func (t *CDPTab) applyUserAgent() {
	if t.browser.userAgent == "" {
		return
	}
	override := proto.EmulationSetUserAgentOverride{UserAgent: t.browser.userAgent}
	_ = override.Call(t.Page)
}

// startWatchers subscribes to console, network and dialog events, so the
// framework records what the page does — and so a blocking dialog is
// auto-dismissed rather than hanging the run.
func (t *CDPTab) startWatchers() {
	page := t.Page
	_ = proto.RuntimeEnable{}.Call(page)
	_ = proto.NetworkEnable{}.Call(page)
	_ = proto.PageEnable{}.Call(page)

	// EachEvent runs the event loop and blocks until the page closes, so it must
	// run in its own goroutine. Calling it inline here deadlocks Ensure — which
	// holds the browser lock — and every browser operation then hangs until the
	// 30s timeout. This was found by the first live run, not by the compiler.
	go page.EachEvent(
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

func (t *CDPTab) recordConsole(level, text string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.console = appendCappedConsole(t.console, contracts.ConsoleMessage{Level: level, Text: text, Time: time.Now()}, t.maxEvents)
}

func (t *CDPTab) recordNetwork(method, url string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.network = appendCappedNetwork(t.network, contracts.NetworkEvent{Method: method, URL: url, Time: time.Now()}, t.maxEvents)
}

func (t *CDPTab) recordDialog(typ, msg string) {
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
	// defaultActionTimeout bounds every element/page wait. Eight seconds is
	// already generous for a control that exists: the polling ladder below ticks
	// in tens of milliseconds, so a real control settles in well under a second.
	// The old 30 s bought nothing but silence, and a caller that got it back could
	// not tell a slow page from a hang.
	defaultActionTimeout = 8 * time.Second
	// Keep the synchronous popup check short. A bounded background tail catches
	// slower window.open calls without making an ordinary click wait for them.
	popupDiscoveryTimeout  = 250 * time.Millisecond
	latePopupWatchTimeout  = 1250 * time.Millisecond
	latePopupAdoptionGrace = 250 * time.Millisecond
	// How long a navigation may wait for the page to go quiet. The document is
	// usually usable in a second or two; the rest is adverts and analytics, and an
	// agent does not need them. Twelve seconds is the point past which waiting is
	// no longer about the page and is just latency.
	defaultNavTimeout = 12 * time.Second
	// actionAttempts is how many times an action re-resolves before giving up.
	// Two, not three: a re-render that kills a handle shows up on the first retry,
	// and a third attempt only lengthened the silence on a page that was never
	// going to work.
	actionAttempts = 2
)

// Act resolves a handle identifier, waits until the element is actionable, and
// runs fn. On failure it re-resolves and retries: a page that re-renders between
// Map and Click is the common failure, and re-resolution is the fix. Carrying
// this is the framework's job, not the caller's (Articles VII and XIII).
// actable wraps the driver's element so a plugin can act on a page without importing
// the driver. It is the only place rod.Element crosses into an action callback, and
// it is one line per method on purpose - anything clever here would be somewhere for
// a driver detail to leak.
type actable struct {
	el     *rod.Element
	frames []string
}

func actionFrames(identifier string) []string {
	path, ok := contracts.DecodeDeep(identifier)
	if !ok || len(path.Frames) == 0 {
		return nil
	}
	return append([]string(nil), path.Frames...)
}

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
		el = el.Timeout(defaultActionTimeout)
		if err := t.waitActionable(el); err != nil {
			return err
		}
		return fn(actable{el: el, frames: frames})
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
		return fn(actable{el: el.Timeout(defaultActionTimeout), frames: frames})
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

func (e *actionabilityError) Error() string {
	if e.detail == "" {
		return "the control is " + e.stage + ", so it was not acted on"
	}
	return "the control is " + e.stage + ", so it was not acted on: " + e.detail
}

func (t *CDPTab) waitActionable(el *rod.Element) error {
	if err := el.WaitVisible(); err != nil {
		return &actionabilityError{stage: "not visible", detail: shortErr(err)}
	}
	if err := el.WaitEnabled(); err != nil {
		return &actionabilityError{stage: "disabled", detail: shortErr(err)}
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

// retry runs fn up to attempts times with linear backoff, returning the last
// error. It is the mechanical part of the resilience layer: a bounded policy,
// not a decision about what to do (Article XIII).
// coveredError means the element cannot be acted on because something is over
// it. Retrying will not help — the overlay is not going to move — so it stops the
// retry loop and carries the explanation.
type coveredError struct{ what string }

func (e *coveredError) Error() string {
	return fmt.Sprintf("not clicked: %s covers it at the click point — dismiss it, or target that element instead", e.what)
}

func retry(ctx context.Context, attempts int, fn func() error) error {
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
	case strings.HasPrefix(identifier, "/"):
		return t.Page.ElementX(identifier)
	case strings.HasPrefix(identifier, "ax:"):
		role, name, nth := splitAX(identifier)
		return t.findByRoleName(ctx, role, name, nth)
	case strings.HasPrefix(identifier, contracts.DeepPrefix):
		return t.resolveDeep(ctx, identifier)
	default:
		// Any other identifier is a CSS selector. It used to be a PinchTab ref,
		// which meant a handle only worked if an external service had produced it.
		return t.Page.Element(identifier)
	}
}

// scanFrameJS runs inside one frame and returns its interactive elements (with
// shadow paths) and the CSS selectors of the iframes it contains, so the caller
// can descend into them at the CDP level.
const scanFrameJS = `() => {
	const tags = new Set(['a','button','input','select','textarea','option']);
	const roles = new Set(['button','link','textbox','checkbox','radio','combobox','menuitem','option','tab','switch','searchbox','slider','spinbutton']);
	const norm = s => (s || '').trim().replace(/\s+/g, ' ');
	const inputType = el => typeof el.type === 'string' ? el.type.toLowerCase() : '';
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
	// The enclosing landmark a person would name to tell two identical elements
	// apart ("the Submit in the Newsletter form").
	const ctxOf = el => {
		let p = el;
		while (p && p !== document.body) {
			const t = p.tagName;
			const role = p.getAttribute('role') || '';
			if (t === 'FORM' || t === 'FIELDSET' || t === 'SECTION' || t === 'NAV' ||
			    t === 'MAIN' || t === 'HEADER' || t === 'FOOTER' || t === 'DIALOG' ||
			    role === 'dialog' || role === 'region' || role === 'search') {
				const h = p.querySelector('h1,h2,h3,h4,h5,legend,caption');
				const label = norm(p.getAttribute('aria-label') || (h ? h.textContent : '') || '');
				if (label) return label;
			}
			p = p.parentElement;
		}
		return '';
	};
	// The label a person sees, which for a radio or a checkbox is the text beside
	// it — not the name="q1" attribute, which means nothing to a reader.
	const labelOf = el => {
		if (el.id) {
			const byFor = document.querySelector('label[for="' + CSS.escape(el.id) + '"]');
			if (byFor) return norm(byFor.textContent);
		}
		const wrap = el.closest('label');
		if (wrap) return norm(wrap.textContent);
		const labelledBy = el.getAttribute('aria-labelledby');
		if (labelledBy) {
			const t = labelledBy.split(/\s+/).map(id => {
				const e = document.getElementById(id);
				return e ? e.textContent : '';
			}).join(' ');
			if (norm(t)) return norm(t);
		}
		return '';
	};

	// A person perceives only what is visible, and so must this: a hidden step of a
	// wizard, or a duplicate of a widget that is not on screen, is not something
	// anyone would try to click — and including it turns one obvious target into an
	// ambiguous pair. Matches Playwright's definition of visible.
	const isVisible = el => {
		if (el.hidden) return false;
		const cs = getComputedStyle(el);
		if (cs.display === 'none' || cs.visibility === 'hidden') return false;
		const r = el.getBoundingClientRect();
		return r.width > 0 && r.height > 0;
	};
	const els = [];
	const frames = [];
const walk = (root, steps, depth) => {
// Keep the scan bounded without hiding ordinary controls at the end of a
// long article, issue list or archive page. The old limit of 80 made those
// targets impossible to find even though they were visible and accessible.
if (depth > 6 || els.length >= 2048) return;
			let nodes;
			try { nodes = root.querySelectorAll('*'); } catch (e) { return; }
					for (const el of nodes) {
						const tag = el.tagName.toLowerCase();
						if (tag === 'iframe' && root === document) { frames.push(cssPath(el)); continue; }
						const explicitRole = (el.getAttribute('role') || '').trim().split(/\s+/)[0];
						const type = inputType(el);
						const isDraggable = el.draggable || el.getAttribute('draggable') === 'true' ||
							el.classList.contains('draggable') || el.hasAttribute('data-draggable');
						let role = explicitRole || tag;
						if (!explicitRole) {
						if (isDraggable && !tags.has(tag)) role = 'draggable';
						else if (tag === 'a' && el.hasAttribute('href')) role = 'link';
						else if (tag === 'button' || tag === 'summary') role = 'button';
					else if (tag === 'textarea') role = 'textbox';
					else if (tag === 'select') role = el.multiple ? 'listbox' : 'combobox';
					else if (tag === 'option') role = 'option';
					else if (tag === 'input') {
						if (type === 'checkbox') role = 'checkbox';
						else if (type === 'radio') role = 'radio';
						else if (type === 'range') role = 'slider';
						else if (type === 'number') role = 'spinbutton';
						else if (['button','submit','reset','image'].includes(type)) role = 'button';
						else if (type === 'search') role = 'searchbox';
						else if (type !== 'hidden' && type !== 'file') role = 'textbox';
					}
				}
			// A field is often empty and unlabelled, its only clue a placeholder or a
			// name attribute. Without these an empty textarea is invisible to map and
			// find, which makes a form impossible to fill.
			const heading = tag === 'a' && (!el.getAttribute('role') || el.getAttribute('role').trim() === 'link')
				? el.querySelector('h1,h2,h3,h4,h5,h6') : null;
				const headingName = norm(heading && (heading.innerText || heading.textContent || ''));
				const fullText = norm(el.innerText || el.textContent || '');
				const conciseHeading = headingName && fullText.length > headingName.length + 32 && fullText.includes(headingName)
					? headingName : '';
				// A tooltip describes an action; it is not the action's name when a
				// person can already read the link or button label.
				const visibleActionName = (tag === 'a' || tag === 'button') ? fullText : '';
				const name = norm(el.getAttribute('aria-label') || labelOf(el) ||
					el.getAttribute('placeholder') || conciseHeading || visibleActionName ||
					el.getAttribute('title') || el.getAttribute('name') || el.value || fullText || '');
					// A visible non-semantic target can still respond to a click through a
					// pointer cursor or a delegated framework handler. Look marks those live
					// nodes before Find/Resolve runs. Exclude document-wide wrappers, and keep
					// the innermost same-name live node so a footer and its label do not become
					// two ambiguous targets; clicking the label still bubbles to its handler.
					const liveGeneric = el.getAttribute('data-owh-live') === '1' &&
						!tags.has(tag) && !roles.has(role) && !isDraggable && tag !== 'html' && tag !== 'body';
					const hasSameNameLiveDescendant = liveGeneric &&
						Array.from(el.querySelectorAll('[data-owh-live="1"]')).some(child => {
							if (!isVisible(child)) return false;
						const childName = norm(child.getAttribute('aria-label') || labelOf(child) ||
							child.getAttribute('title') || child.getAttribute('name') || child.value ||
							child.innerText || child.textContent || '');
						return childName === name;
						});
					if ((tags.has(tag) || roles.has(role) || isDraggable || liveGeneric && !hasSameNameLiveDescendant) && name && isVisible(el)) {
						els.push({ role: role, name: name, ctx: ctxOf(el), steps: steps.concat([{ t: 'e', s: cssPath(el) }]) });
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
func (t *CDPTab) DeepScan(ctx context.Context) (out []contracts.DeepElement, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("deep scan interrupted: %v", p)
		}
	}()
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	if err := t.scanFrame(ctx, t.Page, nil, 0, &out); err != nil {
		// Report it. A swallowed scan error reads as "nothing is on this page",
		// which sends the caller looking for a problem that is ours, not the
		// page's.
		return out, err
	}
	return out, nil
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

func (t *CDPTab) scanFrame(ctx context.Context, page *rod.Page, frameSels []string, depth int, out *[]contracts.DeepElement) error {
	if page == nil {
		return fmt.Errorf("scanning a nil frame")
	}
	if depth > 4 || len(*out) >= 80 {
		return nil
	}
	// Bound the scan. An unbounded evaluation here makes map and find hang on a
	// heavy page with nothing to show for it.
	bctx, cancel := context.WithTimeout(ctx, defaultActionTimeout)
	defer cancel()
	raw, err := page.Context(bctx).Eval(asJSFunc(scanFrameJS))
	if err != nil {
		return fmt.Errorf("scanning the page: %w", err)
	}
	var res struct {
		Els []struct {
			Role  string               `json:"role"`
			Name  string               `json:"name"`
			Ctx   string               `json:"ctx"`
			Steps []contracts.DeepStep `json:"steps"`
		} `json:"els"`
		Frames []string `json:"frames"`
	}
	if s := raw.Value.Str(); s != "" {
		if err := json.Unmarshal([]byte(s), &res); err != nil {
			return fmt.Errorf("reading the scan result: %w", err)
		}
	}
	// Visit child frames before collecting this document's elements. A long
	// navigation or footer can otherwise consume the bounded deep-scan budget
	// before controls inside an iframe are reached.
	for _, fsel := range res.Frames {
		start := len(*out)
		err := recoverFramePanic(func() error {
			ifr, err := page.Context(ctx).Element(fsel)
			if err != nil || ifr == nil {
				return nil // a frame that vanished is not a scan failure
			}
			child, err := ifr.Frame()
			if err != nil || child == nil {
				return nil
			}
			next := make([]string, len(frameSels), len(frameSels)+1)
			copy(next, frameSels)
			next = append(next, fsel)
			return t.scanFrame(ctx, child, next, depth+1, out)
		})
		if err != nil {
			// Drop any partial results from the frame whose execution context
			// disappeared; keep scanning the parent and its remaining frames.
			*out = (*out)[:start]
		}
	}
	for _, e := range res.Els {
		*out = append(*out, contracts.DeepElement{
			Role: e.Role, Name: e.Name, Context: e.Ctx,
			Path: contracts.DeepPath{Frames: frameSels, Steps: e.Steps},
		})
	}
	return nil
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

func (t *CDPTab) scrollFramePathIntoView(ctx context.Context, frames []string) error {
	cur := t.Page.Context(ctx)
	for _, selector := range frames {
		iframe, err := cur.Element(selector)
		if err != nil {
			return fmt.Errorf("frame %q not found: %w", selector, err)
		}
		if err := iframe.Context(ctx).ScrollIntoView(); err != nil {
			return err
		}
		child, err := iframe.Frame()
		if err != nil {
			return err
		}
		cur = child.Context(ctx)
	}
	return nil
}

// toTopLevelPoint maps a point in the final frame's viewport to the top-level
// page's viewport. CDP mouse input is dispatched to the top-level target, while
// getBoundingClientRect inside an iframe is local to that frame.
func (t *CDPTab) toTopLevelPoint(ctx context.Context, frames []string, x, y float64) (float64, float64, error) {
	if len(frames) == 0 {
		return x, y, nil
	}
	cur := t.Page.Context(ctx)
	offsetX, offsetY := 0.0, 0.0
	scaleX, scaleY := 1.0, 1.0
	for _, selector := range frames {
		iframe, err := cur.Element(selector)
		if err != nil {
			return 0, 0, fmt.Errorf("frame %q not found: %w", selector, err)
		}
		res, err := iframe.Context(ctx).Eval(`() => {
			const r = this.getBoundingClientRect();
			const sx = this.offsetWidth ? r.width / this.offsetWidth : 1;
			const sy = this.offsetHeight ? r.height / this.offsetHeight : 1;
			return [r.left, r.top, sx, sy, this.clientLeft, this.clientTop];
		}`)
		if err != nil {
			return 0, 0, err
		}
		if res == nil || len(res.Value.Arr()) < 6 {
			return 0, 0, fmt.Errorf("could not measure frame %q", selector)
		}
		v := res.Value.Arr()
		left, top := v[0].Num(), v[1].Num()
		frameScaleX, frameScaleY := v[2].Num(), v[3].Num()
		if frameScaleX <= 0 || frameScaleY <= 0 {
			return 0, 0, fmt.Errorf("frame %q has an invalid size", selector)
		}
		offsetX += (left + v[4].Num()*frameScaleX) * scaleX
		offsetY += (top + v[5].Num()*frameScaleY) * scaleY
		scaleX *= frameScaleX
		scaleY *= frameScaleY
		child, err := iframe.Frame()
		if err != nil {
			return 0, 0, err
		}
		cur = child.Context(ctx)
	}
	return offsetX + x*scaleX, offsetY + y*scaleY, nil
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

// arrowParams matches a function's parameter list: "()", "(a, b)", "x", or "".
var arrowParams = regexp.MustCompile(`^(\(\s*[\w$,\s]*\)|[\w$]*)?$`)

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

// bounded returns the page bound to a fresh context carrying the action timeout,
// so one slow call cannot run forever without expiring the page for every call
// that follows it.
func (t *CDPTab) Bounded(ctx context.Context) (*rod.Page, context.CancelFunc) {
	bctx, cancel := context.WithTimeout(ctx, defaultActionTimeout)
	return t.Page.Context(bctx), cancel
}

// BoundedFor is Bounded with an explicit timeout.
func (t *CDPTab) BoundedFor(ctx context.Context, d time.Duration) (*rod.Page, context.CancelFunc) {
	bctx, cancel := context.WithTimeout(ctx, d)
	return t.Page.Context(bctx), cancel
}

// Call runs one CDP method on the page, bounded by the action timeout.
func (t *CDPTab) Call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	bctx, cancel := context.WithTimeout(ctx, defaultActionTimeout)
	defer cancel()
	return t.Page.Context(bctx).Call(bctx, string(t.Page.SessionID), method, params)
}

// NoteNavigation records where this tab was told to go. The navigate action drives
// rod directly, so it has to tell the tab — and the tab needs to know, because a
// PDF never becomes the page and leaves no other trace that we asked for one.
func (t *CDPTab) NoteNavigation(url string) { t.navURL = url }

// LastURL is where this tab was last told to navigate.
func (t *CDPTab) LastURL() string { return t.navURL }

// CookieHeader returns a Cookie header value for a URL, taken from the browser's
// own cookie store, so a request made outside the page still carries the session.
func (t *CDPTab) CookieHeader(ctx context.Context, url string) string {
	if err := t.Ensure(ctx); err != nil {
		return ""
	}
	cs, err := t.Page.Cookies([]string{url})
	if err != nil {
		return ""
	}
	parts := make([]string, 0, len(cs))
	for _, c := range cs {
		parts = append(parts, c.Name+"="+c.Value)
	}
	return strings.Join(parts, "; ")
}

// PageIDs returns target ids visible in this tab's browser context, so a caller
// can notice its own popup without observing another tenant's pages.
func pageTargetsInContext(targets []*proto.TargetTargetInfo, contextID proto.BrowserBrowserContextID) []*proto.TargetTargetInfo {
	out := make([]*proto.TargetTargetInfo, 0, len(targets))
	for _, target := range targets {
		if target.Type == proto.TargetTargetInfoTypePage && target.BrowserContextID == contextID {
			out = append(out, target)
		}
	}
	return out
}

func (t *CDPTab) PageIDs(ctx context.Context) []string {
	if t.browser == nil {
		return nil
	}
	t.browser.mu.Lock()
	client := t.browser.client
	page := t.Page
	isolated := t.isolated
	contextID := proto.BrowserBrowserContextID("")
	if isolated {
		if t.contextBrowser == nil {
			t.browser.mu.Unlock()
			return nil
		}
		contextID = t.contextBrowser.BrowserContextID
	}
	t.browser.mu.Unlock()
	if client == nil {
		return nil
	}
	targets, err := proto.TargetGetTargets{}.Call(client.Context(ctx))
	if err != nil {
		return nil
	}
	if !isolated && page != nil {
		if info, ierr := targetInfo(ctx, client, page.TargetID); ierr == nil && info != nil {
			contextID = info.BrowserContextID
		}
	}
	pageTargets := pageTargetsInContext(targets.TargetInfos, contextID)
	out := make([]string, 0, len(pageTargets))
	for _, target := range pageTargets {
		out = append(out, string(target.TargetID))
	}
	return out
}

// FollowNewPage adopts a page that appeared since `before`, and returns its URL.
//
// A click that opens a new window otherwise strands the caller: the page exists,
// but nothing points at it, so the next command acts on the old one and the flow
// looks broken. Following it is what a person does.
func (t *CDPTab) FollowNewPage(ctx context.Context, before []string) (string, bool) {
	if t.browser == nil {
		return "", false
	}
	t.cancelLatePopupWatch()
	t.browser.mu.Lock()
	client := t.browser.client
	currentPage := t.Page
	sourceTargetID := proto.TargetTargetID("")
	if currentPage != nil {
		sourceTargetID = currentPage.TargetID
	}
	isolated := t.isolated
	contextID := proto.BrowserBrowserContextID("")
	if isolated {
		if t.contextBrowser == nil {
			t.browser.mu.Unlock()
			return "", false
		}
		contextID = t.contextBrowser.BrowserContextID
	}
	t.browser.mu.Unlock()
	if client == nil || sourceTargetID == "" {
		return "", false
	}
	if !isolated && currentPage != nil {
		if info, err := targetInfo(ctx, client, currentPage.TargetID); err == nil && info != nil {
			contextID = info.BrowserContextID
		}
	}
	seen := make(map[string]bool, len(before))
	for _, id := range before {
		seen[id] = true
	}
	// Chromium registers targets asynchronously, and some pages defer window.open.
	// First check briefly; if it misses, a bounded background watch preserves the
	// popup without making every successful click wait through the full grace.
	discoveryDeadline := time.Now().Add(popupDiscoveryTimeout)
	for {
		if ctx.Err() != nil {
			return "", false
		}
		if targets, err := (proto.TargetGetTargets{}).Call(client.Context(ctx)); err == nil {
			for _, target := range pageTargetsInContext(targets.TargetInfos, contextID) {
				if !isPopupCandidate(target, contextID, sourceTargetID, seen) {
					continue
				}
				page, err := t.attachPopup(ctx, target.TargetID)
				if err != nil {
					continue
				}
				// Give the new page a moment to have a URL of its own.
				pageDeadline := time.Now().Add(5 * time.Second)
				for time.Now().Before(pageDeadline) {
					if ctx.Err() != nil {
						return "", false
					}
					if info, ierr := targetInfo(ctx, client, page.TargetID); ierr == nil && info.URL != "" && info.URL != "about:blank" {
						break
					}
					select {
					case <-ctx.Done():
						return "", false
					case <-time.After(100 * time.Millisecond):
					}
				}
				exists, checkErr := t.popupTargetExists(ctx, target.TargetID)
				if checkErr != nil {
					if ctx.Err() != nil {
						return "", false
					}
					continue
				}
				if !exists {
					continue
				}
				t.browser.mu.Lock()
				if t.closed {
					t.browser.mu.Unlock()
					return "", false
				}
				t.fallbackPage = currentPage
				t.Page = page
				t.browser.mu.Unlock()
				t.mu.Lock()
				t.genSeen = false
				t.mu.Unlock()
				t.startWatchers()
				u, uerr := t.URL(ctx)
				t.browser.mu.Lock()
				stillCurrent := t.Page == page
				t.browser.mu.Unlock()
				if !stillCurrent {
					return "", false
				}
				if uerr == nil {
					return u, true
				}
				return "", true
			}
		}
		if time.Now().After(discoveryDeadline) {
			t.startLatePopupWatch(client, contextID, sourceTargetID, before)
			return "", false
		}
		select {
		case <-ctx.Done():
			return "", false
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// WaitDownload arms the download catcher, runs trigger (normally a click), and
// returns the file the page produced.
//
// A page that answers with a file instead of a page is otherwise a dead end: the
// click appears to do nothing, because what it produced never became a page. This
// is the shape of a receipt, a statement or an export — the shopping case.
func (b *CDPBrowser) WaitDownload(ctx context.Context, dir string, trigger func() error) (contracts.Download, error) {
	if err := b.connect(ctx); err != nil {
		return contracts.Download{}, err
	}
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "openwebhands-downloads")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return contracts.Download{}, fmt.Errorf("download dir: %w", err)
	}

	wait := b.client.WaitDownload(dir)

	// Trigger first, then wait: the catcher is armed by the call above, and the
	// download may begin before the click returns.
	if err := trigger(); err != nil {
		// A navigation that turns into a download can surface as an error here;
		// the download may still be on its way, so keep waiting.
		_ = err
	}

	done := make(chan *proto.PageDownloadWillBegin, 1)
	go func() { done <- wait() }()

	select {
	case info := <-done:
		if info == nil {
			return contracts.Download{}, fmt.Errorf("nothing downloaded — did the target produce a file?")
		}
		path := filepath.Join(dir, info.GUID)
		var size int64
		if st, serr := os.Stat(path); serr == nil {
			size = st.Size()
		}
		name := info.SuggestedFilename
		if name == "" {
			name = info.GUID
		}
		// Name it what the page suggested. A UUID on disk is useless to a caller
		// who asked for "receipt.txt", and it is the caller who has to open it.
		if final := uniquePath(filepath.Join(dir, sanitizeName(name))); final != path {
			if rerr := os.Rename(path, final); rerr == nil {
				path = final
			}
		}
		return contracts.Download{Name: name, Path: path, URL: info.URL, Bytes: size}, nil
	case <-ctx.Done():
		return contracts.Download{}, fmt.Errorf("download did not finish: %w", ctx.Err())
	}
}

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
	if err := a.el.ScrollIntoView(); err != nil {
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

// keyAliases maps the names a caller is likely to write to what a key event
// needs. Only the keys that change what a page does are listed; anything else is
// a printable character and is handled by resolveKey.
var keyAliases = map[string]struct {
	code string
	vk   int
	text string
}{
	"enter": {"Enter", 13, "\r"}, "return": {"Enter", 13, "\r"},
	"escape": {"Escape", 27, ""}, "esc": {"Escape", 27, ""},
	"tab": {"Tab", 9, ""}, "space": {"Space", 32, " "},
	"backspace": {"Backspace", 8, ""}, "delete": {"Delete", 46, ""},
	"arrowup": {"ArrowUp", 38, ""}, "up": {"ArrowUp", 38, ""},
	"arrowdown": {"ArrowDown", 40, ""}, "down": {"ArrowDown", 40, ""},
	"arrowleft": {"ArrowLeft", 37, ""}, "left": {"ArrowLeft", 37, ""},
	"arrowright": {"ArrowRight", 39, ""}, "right": {"ArrowRight", 39, ""},
	"home": {"Home", 36, ""}, "end": {"End", 35, ""},
	"pageup": {"PageUp", 33, ""}, "pagedown": {"PageDown", 34, ""},
}

// Modifier bits, as CDP defines them.
const (
	modAlt   = 1
	modCtrl  = 2
	modMeta  = 4
	modShift = 8
)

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
	if err := (proto.InputDispatchMouseEvent{
		Type: proto.InputDispatchMouseEventTypeMouseWheel,
		X:    cx, Y: cy, DeltaX: dx, DeltaY: dy,
	}).Call(t.Page); err == nil {
		return nil
	}
	xd, yd := -dx, -dy
	if err := (proto.InputSynthesizeScrollGesture{
		X: cx, Y: cy, XDistance: &xd, YDistance: &yd,
	}).Call(t.Page); err == nil {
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
	page := t.Page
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
	if err := a.el.ScrollIntoView(); err != nil {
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

// findByAccessibilityRoleName resolves the same role/name pair that mapping
// exposed, using Chrome's own computed accessible name instead of recomputing it
// from DOM text. This matters for names composed from hidden labels, aria-hidden
// descendants, and other browser-specific accessible-name rules.
func (t *CDPTab) findByAccessibilityRoleName(ctx context.Context, role, name string, nth int) (*rod.Element, error) {
	if nth < 1 {
		nth = 1
	}
	page := t.Page.Context(ctx)
	tree, err := (proto.AccessibilityGetFullAXTree{}).Call(page)
	if err != nil {
		return nil, fmt.Errorf("reading native accessibility tree: %w", err)
	}
	wantName := strings.Join(strings.Fields(name), " ")
	matched := 0
	for _, node := range tree.Nodes {
		if node.Ignored || node.Role == nil || node.Name == nil || node.BackendDOMNodeID == 0 {
			continue
		}
		if role != "*" && node.Role.Value.Str() != role {
			continue
		}
		if strings.Join(strings.Fields(node.Name.Value.Str()), " ") != wantName {
			continue
		}
		matched++
		if matched != nth {
			continue
		}
		resolved, err := (proto.DOMResolveNode{BackendNodeID: node.BackendDOMNodeID}).Call(page)
		if err != nil {
			return nil, fmt.Errorf("resolving native accessibility node: %w", err)
		}
		if resolved == nil || resolved.Object == nil {
			return nil, fmt.Errorf("native accessibility node has no DOM object")
		}
		el, err := page.ElementFromObject(resolved.Object)
		if err != nil {
			return nil, fmt.Errorf("wrapping native accessibility node: %w", err)
		}
		return el, nil
	}
	return nil, fmt.Errorf("no native accessibility element with role=%q name=%q (found %d)", role, name, matched)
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

// blockJS looks for the two things a flow stops for: a code to scan, and a code
// to type. Both are identified by what the page SAYS, not by a site-specific
// selector, so it works on a site nobody has written an adapter for.
const blockJS = `() => {
  const said = (e) => {
    if (!e) return '';
    return [e.getAttribute && e.getAttribute('aria-label'), e.getAttribute && e.getAttribute('alt'),
            e.getAttribute && e.getAttribute('placeholder'), e.textContent]
           .filter(Boolean).join(' ').toLowerCase();
  };
  const visible = (e) => {
    const r = e.getBoundingClientRect();
    if (r.width < 4 || r.height < 4) return false;
    const st = getComputedStyle(e);
    return st.display !== 'none' && st.visibility !== 'hidden' && parseFloat(st.opacity) > 0.05;
  };
  // A code to SCAN: a square, visible canvas or inline image, with context that
  // says what it is for.
  const scanWords = /scan|qr|whatsapp|link a device|link device|authenticator|set ?up|pair/;
  let qr = null;
  for (const e of document.querySelectorAll('canvas, img, svg')) {
    if (!visible(e)) continue;
    const r = e.getBoundingClientRect();
    if (r.width < 100 || r.height < 100) continue;
    if (Math.abs(r.width - r.height) > Math.max(10, r.width * 0.12)) continue;
    const tag = e.tagName.toLowerCase();
    const src = (e.getAttribute('src') || '');
    const looks = tag === 'canvas' || tag === 'svg' || src.startsWith('data:image');
    if (!looks) continue;
    let ctx = said(e);
    for (let n = e.parentElement, i = 0; n && i < 4; n = n.parentElement, i++) ctx += ' ' + said(n);
    if (scanWords.test(ctx)) {
      qr = { kind: 'qr', detail: said(e).trim().slice(0, 140) || 'a code to scan',
             box: [r.left, r.top, r.width, r.height] };
      break;
    }
  }
  if (qr) return JSON.stringify(qr);
  // A code to TYPE: a one-time-code field, or a short numeric box beside a word
  // that says what it is for.
  const codeWords = /verification|verify|one[- ]time|passcode|security code|code|otp|pin/;
  const inputs = [...document.querySelectorAll('input')].filter(visible);
  let field = inputs.find(i => (i.getAttribute('autocomplete') || '').toLowerCase() === 'one-time-code');
  if (!field) {
    field = inputs.find(i => {
      const numeric = (i.getAttribute('inputmode') || '') === 'numeric';
      const short = Number(i.getAttribute('maxlength') || 0) >= 4 && Number(i.getAttribute('maxlength') || 0) <= 8;
      const len = Number(i.getAttribute('maxlength') || 0);
      let ctx = said(i);
      if (i.id) { const l = document.querySelector('label[for="' + CSS.escape(i.id) + '"]'); ctx += ' ' + said(l); }
      for (let n = i.parentElement, k = 0; n && k < 3; n = n.parentElement, k++) ctx += ' ' + said(n);
      return codeWords.test(ctx) && (numeric || short || len === 0);
    });
  }
  if (field) {
    let name = field.getAttribute('aria-label') || field.getAttribute('placeholder') || field.name || '';
    if (field.id) {
      const l = document.querySelector('label[for="' + CSS.escape(field.id) + '"]');
      if (l && l.textContent.trim()) name = l.textContent.trim();
    }
    const fr = field.getBoundingClientRect();
    return JSON.stringify({ kind: 'code', detail: 'a one-time code', where: name.trim().slice(0, 80),
                            box: [fr.left, fr.top, fr.width, fr.height] });
  }
  return JSON.stringify({ kind: '', detail: '', where: '', box: null });
}`

// FindBlock reports what, if anything, is stopping the flow.
func (t *CDPTab) FindBlock(ctx context.Context) (contracts.Block, error) {
	var b contracts.Block
	res, err := t.Page.Context(ctx).Eval(blockJS)
	if err != nil {
		return b, err
	}
	if res == nil {
		return b, nil
	}
	raw := res.Value.Str()
	if raw == "" {
		// An empty answer is not "nothing is blocking" — it is the probe failing,
		// and reporting it as "nothing" would hide a mid-flow stop behind a
		// cheerful silence.
		return b, fmt.Errorf("the page probe returned nothing")
	}
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		return b, err
	}
	return b, nil
}

// CropPNG captures one rectangle of the page, in CSS pixels.
//
// It is how a code gets out of the browser and into a person's hands. A login QR
// is drawn for a phone's camera to read; nothing else can read it — not the
// agent, not the accessibility tree, not the DOM, which holds only pixels. So
// the honest move is to hand the picture over rather than pretend to decode it.
func (t *CDPTab) CropPNG(ctx context.Context, x, y, w, h float64) ([]byte, error) {
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	if w < 8 || h < 8 {
		return nil, fmt.Errorf("nothing to capture: the box is %.0fx%.0f", w, h)
	}
	res, err := proto.PageCaptureScreenshot{
		Format: proto.PageCaptureScreenshotFormatPng,
		Clip:   &proto.PageViewport{X: x, Y: y, Width: w, Height: h, Scale: 1},
	}.Call(t.Page)
	if err != nil {
		return nil, err
	}
	return res.Data, nil
}

// changeJS counts DOM mutations. It is how a caller can tell whether an action
// changed anything without re-reading the page to find out.
//
// Re-reading the whole page after every action is the single most expensive
// thing this framework did: a click that opened a menu and a click that did
// nothing both cost a full snapshot and accessibility-tree pass, and the second
// one learned nothing. A mutation counter makes "nothing happened" cost one
// number instead of a page.
const changeJS = `(function () {
  if (window.__owh_watching) { return; }
  window.__owh_watching = true;
  window.__owh_gen = window.__owh_gen || 0;
  try {
    new MutationObserver(function () { window.__owh_gen++; })
      .observe(document, { subtree: true, childList: true, attributes: true, characterData: true });
  } catch (e) {}
})();`

// installChangeWatch arms the counter on the current document and on every
// document after it, so the count is always available.
func (t *CDPTab) installChangeWatch() {
	if t.Page == nil {
		return
	}
	_, _ = t.Page.EvalOnNewDocument(changeJS)
	_, _ = t.Page.Eval(changeJS)
}

// PageChanged reports whether the page has moved since the last call: its
// document URL (excluding an in-page fragment) changed, or the DOM mutated.
// A hash-only anchor move does not change the document content and should not
// trigger an expensive full-page accessibility remap. The first call always
// says yes, because nothing has been observed yet.
func (t *CDPTab) PageChanged(ctx context.Context) (bool, error) {
	res, err := t.Page.Context(ctx).Eval(`() => { const u = new URL(location.href); u.hash = ''; return JSON.stringify({g: window.__owh_gen || 0, u: u.href}); }`)
	if err != nil {
		return true, err
	}
	var cur struct {
		G int    `json:"g"`
		U string `json:"u"`
	}
	if err := json.Unmarshal([]byte(res.Value.Str()), &cur); err != nil {
		return true, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	changed := !t.genSeen || t.lastGen != cur.G || t.lastURL != cur.U
	t.lastGen, t.lastURL, t.genSeen = cur.G, cur.U, true
	return changed, nil
}
