package main

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/go-rod/rod"
	"agentbrowser/contracts"
)

// LightpandaBrowser implements contracts.Browser using go-rod with Lightpanda as the CDP backend
type LightpandaBrowser struct {
	browser *rod.Browser
	page   *LightpandaTab
	cdpURL string
}

// LightpandaTab wraps rod.Page to implement contracts.Tab
type LightpandaTab struct {
	Page   *rod.Page // Exported for action plugins to access
	id     string
	browser *rod.Browser
}

// NewLightpandaBrowser creates a new LightpandaBrowser instance
func NewLightpandaBrowser(cdpURL string) *LightpandaBrowser {
	if cdpURL == "" {
		cdpURL = "ws://127.0.0.1:9222"
	}
	return &LightpandaBrowser{cdpURL: cdpURL}
}

func (b *LightpandaBrowser) Launch(ctx context.Context, cfg contracts.LaunchConfig) error {
	// Check if Lightpanda CDP server is reachable
	conn, err := net.DialTimeout("tcp", "127.0.0.1:9222", 2*time.Second)
	if err != nil {
		return fmt.Errorf("Lightpanda CDP server not running. Run scripts/setup-lightpanda.sh first")
	}
	conn.Close()

	// Connect to Lightpanda CDP server
	browser := rod.New().ControlURL(b.cdpURL)
	if err := browser.Connect(); err != nil {
		return fmt.Errorf("failed to connect to Lightpanda CDP server: %v", err)
	}
	b.browser = browser
	return nil
}

func (b *LightpandaBrowser) NewTab(ctx context.Context) (contracts.Tab, error) {
	page, err := b.browser.Page("about:blank")
	if err != nil {
		return nil, err
	}
	b.page = &LightpandaTab{
		Page:   page,
		id:     fmt.Sprintf("tab-%d", 1),
		browser: b.browser,
	}
	return b.page, nil
}

func (b *LightpandaBrowser) Tabs(ctx context.Context) ([]contracts.Tab, error) {
	if b.page == nil {
		return nil, nil
	}
	return []contracts.Tab{b.page}, nil
}

func (b *LightpandaBrowser) SendCDP(ctx context.Context, tab contracts.Tab, method string, params any) (any, error) {
	return nil, nil // Not implemented; use rod's high-level API directly
}

func (b *LightpandaBrowser) Close(ctx context.Context) error {
	if b.browser != nil {
		b.browser.Close()
	}
	return nil
}

// ID returns the tab ID
func (t *LightpandaTab) ID() string {
	return t.id
}

// Navigate navigates to the given URL with auto-wait
func (t *LightpandaTab) Navigate(ctx context.Context, url string) error {
	// rod auto-waits for navigation to complete
	_ = t.Page.MustNavigate(url).MustWaitLoad()
	return nil
}

// URL returns the current page URL
func (t *LightpandaTab) URL(ctx context.Context) (string, error) {
	info := t.Page.MustInfo()
	return info.URL, nil
}

// Close closes the tab
func (t *LightpandaTab) Close(ctx context.Context) error {
	return t.Page.Close()
}
