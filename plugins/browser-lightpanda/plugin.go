package browser

import (
	"context"
	"fmt"
	"net"
	"sync/atomic"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"agentbrowser/contracts"
)

var tabCounter int64

// LightpandaBrowser implements contracts.Browser using go-rod, connecting to a
// CDP endpoint (Lightpanda by default, but any Chrome DevTools Protocol server
// works).
type LightpandaBrowser struct {
	browser *rod.Browser
	page    *LightpandaTab
	cdpURL  string
}

// LightpandaTab wraps rod.Page to implement contracts.Tab.
type LightpandaTab struct {
	Page    *rod.Page // Exported for action plugins to access
	id      string
	browser *rod.Browser
}

// NewLightpandaBrowser creates a new LightpandaBrowser instance.
func NewLightpandaBrowser(cdpURL string) *LightpandaBrowser {
	if cdpURL == "" {
		cdpURL = "ws://127.0.0.1:9222"
	}
	return &LightpandaBrowser{cdpURL: cdpURL}
}

// Launch connects to the CDP server described by cdpURL.
func (b *LightpandaBrowser) Launch(ctx context.Context, cfg contracts.LaunchConfig) error {
	// Derive host:port from the CDP URL for the reachability probe. The default
	// is Lightpanda's 127.0.0.1:9222.
	hostPort := "127.0.0.1:9222"
	if h, ok := cdpHostPort(b.cdpURL); ok {
		hostPort = h
	}

	conn, err := net.DialTimeout("tcp", hostPort, 2*time.Second)
	if err != nil {
		return fmt.Errorf("CDP server not reachable at %s. Run scripts/setup-lightpanda.sh first: %w", hostPort, err)
	}
	conn.Close()

	browser := rod.New().ControlURL(b.cdpURL)
	if err := browser.Connect(); err != nil {
		return fmt.Errorf("failed to connect to CDP server at %s: %w", b.cdpURL, err)
	}
	b.browser = browser
	return nil
}

// NewTab opens a new about:blank tab.
func (b *LightpandaBrowser) NewTab(ctx context.Context) (contracts.Tab, error) {
	page, err := b.browser.Page(proto.TargetCreateTarget{URL: "about:blank"})
	if err != nil {
		return nil, err
	}
	id := atomic.AddInt64(&tabCounter, 1)
	b.page = &LightpandaTab{
		Page:    page,
		id:      fmt.Sprintf("tab-%d", id),
		browser: b.browser,
	}
	return b.page, nil
}

// Tabs returns the currently tracked tab (single-tab implementation).
func (b *LightpandaBrowser) Tabs(ctx context.Context) ([]contracts.Tab, error) {
	if b.page == nil {
		return nil, nil
	}
	return []contracts.Tab{b.page}, nil
}

// SendCDP is intentionally not implemented at this layer; use the high-level
// Browser/Tab API or go-rod directly. It returns an explicit error rather than a
// silent nil so callers are not misled.
func (b *LightpandaBrowser) SendCDP(ctx context.Context, tab contracts.Tab, method string, params any) (any, error) {
	return nil, fmt.Errorf("SendCDP is not implemented; use the high-level Browser/Tab API")
}

// GetCookies returns all cookies visible to the browser.
func (b *LightpandaBrowser) GetCookies(ctx context.Context) ([]contracts.Cookie, error) {
	if b.browser == nil {
		return nil, fmt.Errorf("browser not connected")
	}
	cs, err := b.browser.GetCookies()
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
	if b.browser == nil {
		return fmt.Errorf("browser not connected")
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
	return b.browser.SetCookies(params)
}

// Close shuts down the underlying browser.
func (b *LightpandaBrowser) Close(ctx context.Context) error {
	if b.browser != nil {
		return b.browser.Close()
	}
	return nil
}

// ID returns the tab ID.
func (t *LightpandaTab) ID() string { return t.id }

// Navigate navigates to the given URL, waiting for load.
func (t *LightpandaTab) Navigate(ctx context.Context, url string) error {
	return t.Page.Navigate(url)
}

// URL returns the current page URL.
func (t *LightpandaTab) URL(ctx context.Context) (string, error) {
	info, err := t.Page.Info()
	if err != nil {
		return "", err
	}
	return info.URL, nil
}

// Eval runs a JavaScript expression and returns its value as a string.
func (t *LightpandaTab) Eval(ctx context.Context, js string) (string, error) {
	res, err := t.Page.Context(ctx).Eval(js)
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
	return t.Page.Close()
}

// Back navigates to the previous page in history.
func (t *LightpandaTab) Back(ctx context.Context) error {
	return t.Page.NavigateBack()
}

// Forward navigates to the next page in history.
func (t *LightpandaTab) Forward(ctx context.Context) error {
	return t.Page.NavigateForward()
}

// Reload reloads the current page.
func (t *LightpandaTab) Reload(ctx context.Context) error {
	return t.Page.Reload()
}

// WaitFor blocks until `condition` (a JS expression) is truthy or the timeout
// elapses. Use it instead of fixed sleeps to make navigation resilient.
func (t *LightpandaTab) WaitFor(ctx context.Context, condition string, timeout time.Duration) error {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return t.Page.Context(ctx).Timeout(timeout).Wait(&rod.EvalOptions{JS: condition, ByValue: true})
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
