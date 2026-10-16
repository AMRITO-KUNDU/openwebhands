package contracts

import (
	"context"
	"time"
)

type Browser interface {
	Launch(ctx context.Context, cfg LaunchConfig) error
	Close(ctx context.Context) error

	// Tabs.
	NewTab(ctx context.Context) (Tab, error)
	OpenTab(ctx context.Context) (Tab, error)
	Tabs(ctx context.Context) ([]Tab, error)
	CurrentTab(ctx context.Context) (Tab, error)
	SwitchTab(ctx context.Context, id string) error
	CloseTab(ctx context.Context, id string) error

	SendCDP(ctx context.Context, tab Tab, method string, params any) (any, error)

	// Cookies back session persistence.
	GetCookies(ctx context.Context) ([]Cookie, error)
	SetCookies(ctx context.Context, cookies []Cookie) error
}

// Tab is the surface an agent drives. It covers navigation (including history),
// reading state, evaluating script, waiting for conditions, and capturing a
// screenshot — the primitives a "browser for LLMs" needs to move across multiple
// pages, not just scrape one.
type Tab interface {
	ID() string
	Navigate(ctx context.Context, url string) error
	URL(ctx context.Context) (string, error)
	Close(ctx context.Context) error

	// History and reload.
	Back(ctx context.Context) error
	Forward(ctx context.Context) error
	Reload(ctx context.Context) error

	// Eval runs a JavaScript expression and returns its value as a string.
	Eval(ctx context.Context, js string) (string, error)

	// WaitFor blocks until the JavaScript expression `condition` evaluates to a
	// truthy value, or the timeout elapses. This is the primary resilience tool:
	// it replaces fixed sleeps with a real signal that the page is ready.
	WaitFor(ctx context.Context, condition string, timeout time.Duration) error

	// Screenshot captures the page as PNG bytes (the whole page if fullPage).
	// This is the visual fallback for pages structure cannot describe.
	Screenshot(ctx context.Context, fullPage bool) ([]byte, error)

	// PDF renders the page to PDF bytes.
	PDF(ctx context.Context, opts PDFOptions) ([]byte, error)

	// Emulate overrides device metrics, locale, geolocation, colour scheme and
	// network state. Zero values leave that override untouched.
	Emulate(ctx context.Context, e Emulation) error

	// BlockURLs blocks requests whose URL matches any of the given patterns.
	// The primitive behind deterministic runs: block the tracker that changes
	// every time, and a test stops flapping.
	BlockURLs(ctx context.Context, patterns []string) error

	// DeepScan returns every interactive element in the page, including those
	// inside iframes (cross-origin included) and open shadow roots, each with a
	// path that can be re-resolved.
	DeepScan(ctx context.Context) ([]DeepElement, error)
}

// Emulation overrides how the page presents itself. Zero values leave the
// corresponding override untouched.
type Emulation struct {
	Width, Height       int
	DeviceScale         float64
	Mobile              bool
	UserAgent           string
	Timezone            string
	Locale              string
	Latitude, Longitude float64
	Offline             bool
	ColorScheme         string // "light" or "dark"
}

// PDFOptions controls PDF export.
type PDFOptions struct {
	Landscape       bool
	PrintBackground bool
}

type LaunchConfig struct {
	Headless    bool
	UserDataDir string
	ExecPath    string

	// Mode is "attach" (default — connect to an existing CDP endpoint) or
	// "launch" (start our own browser). Launch mode is required for Proxy and
	// ExtraArgs, which cannot be applied to a browser we merely attached to.
	Mode string

	// Proxy is an HTTP/SOCKS proxy URL, e.g. "http://user:pass@host:port".
	// Honoured in launch mode only.
	Proxy string

	// UserAgent overrides the browser's user agent. Applied over CDP, so it
	// works in both attach and launch mode.
	UserAgent string

	// ExtraArgs are extra browser flags such as "no-sandbox". Launch mode only.
	ExtraArgs []string
}
