package browser

import (
	"context"
	"fmt"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"agentbrowser/contracts"
)

// RodBrowser implements contracts.Browser using go-rod
type RodBrowser struct {
	browser   *rod.Browser
	page     *RodPage
	launcher *launcher.Launcher
}

// RodPage wraps rod.Page to implement contracts.Tab
type RodPage struct {
	Page   *rod.Page // Exported for action plugins to access
	id     string
	browser *rod.Browser
}

func (b *RodBrowser) Launch(ctx context.Context, cfg contracts.LaunchConfig) error {
	// Create launcher with options
	l := launcher.New().
		Headless(cfg.Headless).
		NoSandbox(true)

	if cfg.UserDataDir != "" {
		l = l.UserDataDir(cfg.UserDataDir)
	}
	if cfg.ExecPath != "" {
		l = l.Bin(cfg.ExecPath)
	}

	// Launch the browser
	debugURL, err := l.Launch()
	if err != nil {
		return err
	}
	b.launcher = l

	// Connect to the browser
	browser := rod.New().ControlURL(debugURL)
	if err := browser.Connect(); err != nil {
		return err
	}
	b.browser = browser
	return nil
}

func (b *RodBrowser) NewTab(ctx context.Context) (contracts.Tab, error) {
	page, err := b.browser.Page(proto.TargetCreateTarget{URL: "about:blank"})
	if err != nil {
		return nil, err
	}
	b.page = &RodPage{
		Page:   page,
		id:     fmt.Sprintf("tab-%d", 1),
		browser: b.browser,
	}
	return b.page, nil
}

func (b *RodBrowser) Tabs(ctx context.Context) ([]contracts.Tab, error) {
	if b.page == nil {
		return nil, nil
	}
	return []contracts.Tab{b.page}, nil
}

func (b *RodBrowser) SendCDP(ctx context.Context, tab contracts.Tab, method string, params any) (any, error) {
	return nil, nil // Not implemented; use rod's high-level API directly
}

func (b *RodBrowser) Close(ctx context.Context) error {
	if b.browser != nil {
		b.browser.Close()
	}
	if b.launcher != nil {
		b.launcher.Cleanup()
		b.launcher.Kill()
	}
	return nil
}

// ID returns the tab ID
func (t *RodPage) ID() string {
	return t.id
}

// Navigate navigates to the given URL with auto-wait
func (t *RodPage) Navigate(ctx context.Context, url string) error {
	// rod auto-waits for navigation to complete
	_ = t.Page.MustNavigate(url).MustWaitLoad()
	return nil
}

// URL returns the current page URL
func (t *RodPage) URL(ctx context.Context) (string, error) {
	info := t.Page.MustInfo()
	return info.URL, nil
}

// Close closes the tab
func (t *RodPage) Close(ctx context.Context) error {
	return t.Page.Close()
}
