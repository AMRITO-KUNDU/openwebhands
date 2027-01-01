package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/cdp"
	"github.com/go-rod/rod/lib/proto"
)

// Launching or attaching: how this driver finds a browser at all.
//
// It tries an explicit CDP URL, then a running browser on the usual ports, then
// an installed Chrome, Chromium or Edge. The order is the product: attach to what
// the person already has before starting anything.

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
	resp, err := (&http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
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
	client := rod.New().NoDefaultDevice().ControlURL("").Client(&requestContextCDPClient{CDPClient: transport})
	setup := &popupAttachContext{Context: client.GetContext(), request: ctx}
	defer setup.clearRequest()
	client = client.Context(setup)
	if err := client.Connect(); err != nil {
		return nil, err
	}
	return client, nil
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

	if !launched && client != nil && b.agentTraceActive {
		_ = (proto.TracingEnd{}).Call(client.Context(ctx))
	}
	for _, tab := range tabs {
		tab.stopRoutes(ctx)
		if !launched && tab.agentProfilerActive && tab.Page != nil {
			_ = (proto.ProfilerDisable{}).Call(tab.Page.Context(ctx))
		}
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

func (t *CDPTab) Close(ctx context.Context) error {
	t.stopRoutes(ctx)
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
		closeErr = page.Context(ctx).Close()
	} else if t.existingTarget != "" && t.browser != nil && t.browser.client != nil {
		_, closeErr = (proto.TargetCloseTarget{TargetID: t.existingTarget}).Call(t.browser.client.Context(ctx))
	}
	if contextBrowser != nil {
		if err := contextBrowser.Close(); closeErr == nil {
			closeErr = err
		}
	}
	return closeErr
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
