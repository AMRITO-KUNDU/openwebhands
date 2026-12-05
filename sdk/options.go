package stagehand

import "time"

// Options is the instance configuration. It mirrors the Stagehand constructor:
// env, headless, model, timeout — plus the handful of things this driver needs
// (where the browser is, which profile, which proxy).
type Options struct {
	Env         Env
	Headless    bool
	Mode        string // "launch" (own the browser) or "attach" (drive one already running)
	CDPURL      string
	UserDataDir string
	ExecPath    string
	Proxy       string
	UserAgent   string
	BrowserArgs []string
	Extensions  []string

	// Timeout bounds one public call: act, observe, extract, agent step.
	Timeout time.Duration
	// MaxElements caps one snapshot.
	MaxElements int

	// Model is the optional brain. Nil is the default and the intended state:
	// every method then answers deterministically from the page itself.
	Model Model
	// Logger receives one line per call. Nil discards.
	Logger func(format string, args ...any)
}

func defaultOptions() Options {
	return Options{
		Env:         Local,
		Headless:    true,
		Mode:        "launch",
		CDPURL:      "ws://127.0.0.1:9222",
		Timeout:     45 * time.Second,
		MaxElements: 400,
		Logger:      func(string, ...any) {},
	}
}

// Option configures a Stagehand.
type Option func(*Options)

// WithEnv sets where the browser runs. LOCAL is the only supported value.
func WithEnv(e Env) Option { return func(o *Options) { o.Env = e } }

// WithHeadless runs the browser without a window.
func WithHeadless(v bool) Option { return func(o *Options) { o.Headless = v } }

// WithMode is "launch" (start and own a browser) or "attach" (drive one that is
// already running at CDPURL).
func WithMode(m string) Option { return func(o *Options) { o.Mode = m } }

// WithCDPURL is the DevTools endpoint to attach to.
func WithCDPURL(u string) Option { return func(o *Options) { o.CDPURL = u } }

// WithUserDataDir keeps a persistent profile, so a login survives a restart.
func WithUserDataDir(d string) Option { return func(o *Options) { o.UserDataDir = d } }

// WithExecPath points at a specific Chrome or Chromium binary.
func WithExecPath(p string) Option { return func(o *Options) { o.ExecPath = p } }

// WithProxy routes the browser through one fixed proxy.
func WithProxy(p string) Option { return func(o *Options) { o.Proxy = p } }

// WithUserAgent overrides the browser's user agent.
func WithUserAgent(u string) Option { return func(o *Options) { o.UserAgent = u } }

// WithBrowserArgs adds launch flags, such as no-sandbox in a container.
func WithBrowserArgs(a ...string) Option { return func(o *Options) { o.BrowserArgs = a } }

// WithExtensions loads unpacked extension directories. Launch mode only.
func WithExtensions(e ...string) Option { return func(o *Options) { o.Extensions = e } }

// WithTimeout bounds one public call.
func WithTimeout(d time.Duration) Option { return func(o *Options) { o.Timeout = d } }

// WithMaxElements caps one snapshot.
func WithMaxElements(n int) Option { return func(o *Options) { o.MaxElements = n } }

// WithModel injects a brain. Without one, every method answers from the page.
func WithModel(m Model) Option { return func(o *Options) { o.Model = m } }

// WithLogger receives one line per call.
func WithLogger(f func(format string, args ...any)) Option {
	return func(o *Options) {
		if f != nil {
			o.Logger = f
		}
	}
}
