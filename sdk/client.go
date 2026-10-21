// Package agentbrowser is the embeddable Go SDK — the same engine the CLI and
// the MCP server use, as a library. Drive a real browser from Go with stable
// refs, actionability waits, retries and delta-only results, without a daemon,
// a subprocess or a runtime other than Go.
//
//	c, err := agentbrowser.New(ctx, agentbrowser.Config{})
//	if err != nil { return err }
//	defer c.Close()
//
//	if _, err := c.Navigate(ctx, "https://example.com"); err != nil { return err }
//	page, err := c.Map(ctx)
//	// page.Elements[i].Handle is the ref you click or fill.
//	_, err = c.Click(ctx, page.Elements[0].Handle)
package agentbrowser

import (
	"context"
	"time"

	"agentbrowser/contracts"
	browser "agentbrowser/plugins/browser-lightpanda"
	dispatcher "agentbrowser/plugins/dispatcher-default"
	mapper "agentbrowser/plugins/mapper-zerodom"
)

// Config configures a Client. The zero value attaches to a local browser on
// ws://127.0.0.1:9222.
type Config struct {
	// CDPURL is the CDP endpoint to attach to (default ws://127.0.0.1:9222).
	CDPURL string
	// Mode is "attach" (default) or "launch". Launch starts our own browser,
	// which is required for Proxy and ExtraArgs.
	Mode string
	// Proxy is an HTTP/SOCKS proxy URL (launch mode only).
	Proxy string
	// UserAgent overrides the user agent (applied in both modes).
	UserAgent string
	// Headless applies in launch mode.
	Headless bool
	// ExtraArgs are extra browser flags (launch mode only).
	ExtraArgs []string
	// PinchTabURL is optional; leave empty to use the built-in DOM mapper.
	PinchTabURL string
}

// Client is an embedded browser session. It is not safe for concurrent use —
// give each goroutine its own Client, or serialise calls.
type Client struct {
	browser  *browser.LightpandaBrowser
	mapper   *mapper.ZeroDOMMapper
	actions  *dispatcher.Dispatcher
	tab      contracts.Tab
	observer contracts.Observer
}

// New starts a client. The browser connects lazily on first use, so New succeeds
// even before a browser is reachable.
func New(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.CDPURL == "" {
		cfg.CDPURL = "ws://127.0.0.1:9222"
	}
	if cfg.Mode == "" {
		cfg.Mode = "attach"
	}
	b := browser.NewLightpandaBrowser(cfg.CDPURL)
	if err := b.Launch(ctx, contracts.LaunchConfig{
		Headless:  cfg.Headless,
		Mode:      cfg.Mode,
		Proxy:     cfg.Proxy,
		UserAgent: cfg.UserAgent,
		ExtraArgs: cfg.ExtraArgs,
	}); err != nil {
		return nil, err
	}
	tab, err := b.NewTab(ctx)
	if err != nil {
		return nil, err
	}
	m := mapper.NewZeroDOMMapper(cfg.PinchTabURL)
	c := &Client{
		browser: b,
		mapper:  m,
		actions: dispatcher.New(m.HandleMap, m),
		tab:     tab,
	}
	if obs, ok := tab.(contracts.Observer); ok {
		c.observer = obs
	}
	return c, nil
}

// Close releases the browser. It does not close a browser we merely attached to,
// so it is safe to call against the user's own Chrome.
func (c *Client) Close() error { return c.browser.Close(context.Background()) }

// Tab exposes the underlying tab for advanced use.
func (c *Client) Tab() contracts.Tab { return c.tab }

// ---- Navigation ----

// Navigate goes to url and returns the delta it produced.
func (c *Client) Navigate(ctx context.Context, url string) (contracts.ActionResult, error) {
	return c.actions.Navigate(ctx, c.tab, url)
}

func (c *Client) Back(ctx context.Context) error    { return c.tab.Back(ctx) }
func (c *Client) Forward(ctx context.Context) error { return c.tab.Forward(ctx) }
func (c *Client) Reload(ctx context.Context) error  { return c.tab.Reload(ctx) }
func (c *Client) URL(ctx context.Context) (string, error) {
	return c.tab.URL(ctx)
}

// ---- Reading ----

// Map returns the page's interactive elements, each with a stable ref.
func (c *Client) Map(ctx context.Context) (contracts.PageState, error) {
	return c.mapper.Map(ctx, c.tab)
}

// Snapshot returns the accessibility tree as compact text.
func (c *Client) Snapshot(ctx context.Context) (string, error) {
	return c.mapper.Snapshot(ctx, c.tab)
}

// Read returns the page's readable text, capped by opts.
func (c *Client) Read(ctx context.Context, opts contracts.ReadOptions) (contracts.PageContent, error) {
	return c.mapper.Read(ctx, c.tab, opts)
}

// Find locates elements by text (default), regex or role, and returns their refs.
func (c *Client) Find(ctx context.Context, query, by string) ([]contracts.Element, error) {
	return c.mapper.Find(ctx, c.tab, query, by)
}

// ---- Acting ----

func (c *Client) Click(ctx context.Context, ref string) (contracts.ActionResult, error) {
	return c.actions.Click(ctx, c.tab, ref)
}
func (c *Client) Fill(ctx context.Context, ref, value string) (contracts.ActionResult, error) {
	return c.actions.Fill(ctx, c.tab, ref, value)
}
func (c *Client) Select(ctx context.Context, ref, value string) (contracts.ActionResult, error) {
	return c.actions.Select(ctx, c.tab, ref, value)
}
func (c *Client) Check(ctx context.Context, ref string, checked bool) (contracts.ActionResult, error) {
	return c.actions.Check(ctx, c.tab, ref, checked)
}
func (c *Client) Upload(ctx context.Context, ref, path string) (contracts.ActionResult, error) {
	return c.actions.Upload(ctx, c.tab, ref, path)
}
func (c *Client) Submit(ctx context.Context, ref string) (contracts.ActionResult, error) {
	return c.actions.Submit(ctx, c.tab, ref)
}

// ---- Verifying ----

// Wait blocks until a JS condition is truthy, or the timeout elapses.
func (c *Client) Wait(ctx context.Context, condition string, timeout time.Duration) error {
	return c.tab.WaitFor(ctx, condition, timeout)
}
func (c *Client) Eval(ctx context.Context, script string) (string, error) {
	return c.actions.Eval(ctx, c.tab, script)
}

// Extract pulls named fields out of the page by CSS selector, returning JSON.
func (c *Client) Extract(ctx context.Context, fieldsJSON string) (string, error) {
	return c.actions.Extract(ctx, c.tab, fieldsJSON)
}
func (c *Client) Assert(ctx context.Context, condition string) (contracts.ActionResult, error) {
	return c.actions.Assert(ctx, c.tab, condition)
}

// TOTP generates a 2FA code from a base32 secret.
func (c *Client) TOTP(secret string) (string, error) { return c.actions.TOTP(secret) }

// ---- Media, emulation and request control ----

func (c *Client) Screenshot(ctx context.Context, fullPage bool) ([]byte, error) {
	return c.tab.Screenshot(ctx, fullPage)
}
func (c *Client) PDF(ctx context.Context, opts contracts.PDFOptions) ([]byte, error) {
	return c.tab.PDF(ctx, opts)
}
func (c *Client) Block(ctx context.Context, patterns []string) error {
	return c.tab.BlockURLs(ctx, patterns)
}
func (c *Client) Emulate(ctx context.Context, e contracts.Emulation) error {
	return c.tab.Emulate(ctx, e)
}

// ---- Observation ----

// Console returns the console messages the page produced.
func (c *Client) Console() []contracts.ConsoleMessage {
	if c.observer == nil {
		return nil
	}
	return c.observer.Console()
}

// Network returns the requests the page made.
func (c *Client) Network() []contracts.NetworkEvent {
	if c.observer == nil {
		return nil
	}
	return c.observer.Network()
}

// Dialogs returns the JavaScript dialogs seen (they are auto-dismissed).
func (c *Client) Dialogs() []contracts.Dialog {
	if c.observer == nil {
		return nil
	}
	return c.observer.Dialogs()
}

// ---- Tabs ----

// NewTab opens a tab and makes it current.
func (c *Client) NewTab(ctx context.Context) error {
	t, err := c.browser.NewTab(ctx)
	if err != nil {
		return err
	}
	c.use(t)
	return nil
}

// Tabs lists open tab ids.
func (c *Client) Tabs(ctx context.Context) ([]string, error) {
	ts, err := c.browser.Tabs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		out = append(out, t.ID())
	}
	return out, nil
}

// SwitchTab makes the tab with the given id current.
func (c *Client) SwitchTab(ctx context.Context, id string) error {
	if err := c.browser.SwitchTab(ctx, id); err != nil {
		return err
	}
	t, err := c.browser.CurrentTab(ctx)
	if err != nil {
		return err
	}
	c.use(t)
	return nil
}

// use adopts a tab, keeping the observer in step with it.
func (c *Client) use(t contracts.Tab) {
	c.tab = t
	if obs, ok := t.(contracts.Observer); ok {
		c.observer = obs
	} else {
		c.observer = nil
	}
}
