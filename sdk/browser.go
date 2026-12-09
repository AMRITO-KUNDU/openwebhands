package stagehand

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"openwebhands/contracts"
	"openwebhands/kernel"
	"openwebhands/plugins/actions"
	cdp "openwebhands/plugins/browser-cdp"
	dommapper "openwebhands/plugins/mapper-dom"
)

// Browser is one Chrome or Chromium process, and the pages in it.
//
// It is created by LaunchLocalBrowser and handed to Create, which is Stagehand's
// split: the browser is a browser, and the client that acts on it is separate.
type Browser struct {
	inner    contracts.Browser
	snapshot contracts.Snapshotter
	runner   contracts.Runner
	registry *kernel.Registry

	policy policyHolder

	mu     sync.Mutex
	pages  map[string]*Page
	order  []string
	active *Page
	closed bool
}

// LaunchLocalBrowser starts a local Chrome or Chromium and opens one page.
func LaunchLocalBrowser(ctx context.Context, options *LocalBrowserLaunchOptions) (*Browser, error) {
	opts := LocalBrowserLaunchOptions{}
	if options != nil {
		opts = *options
	}
	if err := opts.validate(); err != nil {
		return nil, err
	}

	extra := append([]string{}, opts.Args...)
	if opts.IgnoreHTTPSErrors {
		extra = append(extra, "ignore-certificate-errors")
	}
	if opts.ChromiumSandbox != nil && !*opts.ChromiumSandbox {
		extra = append(extra, "no-sandbox")
	}
	if opts.Viewport != nil && opts.Viewport.Width > 0 && opts.Viewport.Height > 0 {
		extra = append(extra, fmt.Sprintf("window-size=%d,%d", opts.Viewport.Width, opts.Viewport.Height))
	}
	if opts.Locale != "" {
		extra = append(extra, "--lang="+opts.Locale)
	}

	proxy := ""
	if opts.Proxy != nil {
		proxy = opts.Proxy.Server
	}

	inner := cdp.NewCDPBrowser("")
	if err := inner.Launch(ctx, contracts.LaunchConfig{
		Headless:    opts.Headless,
		UserDataDir: opts.UserDataDir,
		ExecPath:    opts.ExecutablePath,
		Mode:        "launch",
		Proxy:       proxy,
		ExtraArgs:   extra,
	}); err != nil {
		return nil, fmt.Errorf("launch browser: %w", err)
	}

	snapshotter := dommapper.New()
	runner := actions.New()
	registry := kernel.NewRegistry(snapshotter, runner)

	b := &Browser{
		inner:    inner,
		snapshot: snapshotter,
		runner:   runner,
		registry: registry,
		pages:    map[string]*Page{},
	}
	deps := kernel.Dependencies{Browser: inner, Snapshotter: snapshotter, Runner: runner, Bus: kernel.NewBus()}
	if err := registry.Start(ctx, deps); err != nil {
		_ = inner.Close(context.Background())
		return nil, fmt.Errorf("start plugins: %w", err)
	}

	if _, err := b.newPage(ctx); err != nil {
		_ = inner.Close(context.Background())
		return nil, err
	}
	return b, nil
}

// validate refuses the launch options this build cannot honour.
//
// Silently ignoring them is how a caller ends up debugging a browser that is not
// the one it asked for: a downloads path that captures nothing, a devtools
// window that never opens.
func (o LocalBrowserLaunchOptions) validate() error {
	var unsupported []string
	if o.Devtools {
		unsupported = append(unsupported, "Devtools")
	}
	if o.HasTouch {
		unsupported = append(unsupported, "HasTouch")
	}
	if o.DeviceScaleFactor != nil {
		unsupported = append(unsupported, "DeviceScaleFactor")
	}
	if o.DownloadsPath != "" {
		unsupported = append(unsupported, "DownloadsPath")
	}
	if o.AcceptDownloads != nil && *o.AcceptDownloads {
		unsupported = append(unsupported, "AcceptDownloads")
	}
	if o.IgnoreDefaultArgs != nil && (o.IgnoreDefaultArgs.All || len(o.IgnoreDefaultArgs.Args) > 0) {
		unsupported = append(unsupported, "IgnoreDefaultArgs")
	}
	if o.PreserveUserDataDir {
		unsupported = append(unsupported, "PreserveUserDataDir")
	}
	if len(unsupported) > 0 {
		return fmt.Errorf("LocalBrowserLaunchOptions not supported by this build: %s", strings.Join(unsupported, ", "))
	}
	return nil
}

// Context returns the browser's context. There is one per browser, as in
// Playwright's local launch.
func (b *Browser) Context() (*BrowserContext, error) {
	if b == nil {
		return nil, errors.New("nil browser")
	}
	return &BrowserContext{browser: b}, nil
}

// Close stops the pages, the plugins and the browser.
func (b *Browser) Close(ctx context.Context) error {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil
	}
	b.closed = true
	b.mu.Unlock()

	if b.registry != nil {
		b.registry.Stop(ctx)
	}
	return b.inner.Close(ctx)
}

// newPage opens a tab and wraps it.
func (b *Browser) newPage(ctx context.Context) (*Page, error) {
	tab, err := b.inner.NewTab(ctx)
	if err != nil {
		return nil, fmt.Errorf("open a page: %w", err)
	}
	p := &Page{browser: b, tab: tab}
	b.mu.Lock()
	b.pages[tab.ID()] = p
	b.order = append(b.order, tab.ID())
	b.active = p
	b.mu.Unlock()
	return p, nil
}

// pagesNow lists the open pages, oldest first, wrapping any tab it has not seen.
func (b *Browser) pagesNow(ctx context.Context) ([]*Page, error) {
	tabs, err := b.inner.Tabs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list pages: %w", err)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]*Page, 0, len(tabs))
	for _, tab := range tabs {
		if p, ok := b.pages[tab.ID()]; ok {
			out = append(out, p)
			continue
		}
		p := &Page{browser: b, tab: tab}
		b.pages[tab.ID()] = p
		b.order = append(b.order, tab.ID())
		out = append(out, p)
	}
	if b.active == nil && len(out) > 0 {
		b.active = out[0]
	}
	return out, nil
}

// activePage is the page a Stagehand call targets when none is given.
func (b *Browser) activePage(ctx context.Context) (*Page, error) {
	b.mu.Lock()
	active := b.active
	b.mu.Unlock()
	if active != nil {
		return active, nil
	}
	pages, err := b.pagesNow(ctx)
	if err != nil {
		return nil, err
	}
	if len(pages) == 0 {
		return b.newPage(ctx)
	}
	return pages[0], nil
}
