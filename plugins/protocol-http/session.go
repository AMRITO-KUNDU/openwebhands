package httpapi

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

// DefaultSession is the session a call gets when it names none. It is what makes
// the daemon usable from a one-line curl: there is no handle to create and none
// to pass.
const DefaultSession = "default"

// hydration is what one snapshot left behind for the page it was taken on: the
// url it described, and what each bracketed id in the tree resolves to.
//
// Ids are only meaningful against the page they came from, so the url is kept
// beside them and compared before a click. A stale id fails with the same message
// MCP gives, because an agent that learned one dialect should not have to learn a
// second.
type hydration struct {
	url       string
	xpathByID map[string]string
}

// session is one browser with one client over it.
//
// Calls into a session are serialised. Chrome is not a concurrent data structure,
// and a caller that fires two clicks at once wants them in the order it sent
// them, not interleaved.
type session struct {
	name string

	mu        sync.Mutex
	browser   *openwebhands.Browser
	client    *openwebhands.Client
	hydration map[string]hydration
	delta     openwebhands.SnapshotHistory
	visual    map[string]screenshotBaseline
	created   time.Time
	lastUsed  time.Time
}

// newSession launches a browser and a client over it.
func newSession(ctx context.Context, name string, options Options) (*session, error) {
	launch := &openwebhands.LocalBrowserLaunchOptions{
		Headless:       options.Headless,
		UserDataDir:    options.UserDataDir,
		ExecutablePath: options.ExecutablePath,
		Args:           options.Args,
	}
	if options.ProxyServer != "" {
		launch.Proxy = &openwebhands.LocalProxyConfig{Server: options.ProxyServer}
	}
	var browser *openwebhands.Browser
	var err error
	if options.CLIOnlyCDP != "" && options.CLIExtras {
		browser, err = openwebhands.AttachLocalCDP(ctx, options.CLIOnlyCDP)
	} else {
		browser, err = openwebhands.LaunchLocalBrowserWithPlugins(ctx, launch, options.EnginePlugins)
	}
	if err != nil {
		return nil, fmt.Errorf("launch browser: %w", err)
	}
	create := openwebhands.CreateOptions{Browser: browser}
	if options.DOMSettleTimeoutMS > 0 {
		create.DOMSettleTimeoutMs = &options.DOMSettleTimeoutMS
	}
	client, err := openwebhands.Create(ctx, create)
	if err != nil {
		_ = browser.Close(context.Background())
		return nil, fmt.Errorf("create client: %w", err)
	}
	now := time.Now()
	return &session{
		name:      name,
		browser:   browser,
		client:    client,
		hydration: map[string]hydration{},
		created:   now,
		lastUsed:  now,
	}, nil
}

// page is the page a call applies to: the active one, or a new tab when the
// browser has none open.
func (s *session) page(ctx context.Context) (*openwebhands.Page, error) {
	context, err := s.browser.Context()
	if err != nil {
		return nil, err
	}
	return context.ActivePage(ctx)
}

// snapshot takes a snapshot and remembers what its ids mean.
func (s *session) snapshot(ctx context.Context, page *openwebhands.Page, options *openwebhands.PageSnapshotOptions) (*openwebhands.SnapshotResult, error) {
	tree, err := page.AgentSnapshot(ctx, options)
	if err != nil {
		return nil, err
	}
	url, err := page.URL(ctx)
	if err != nil {
		return nil, err
	}
	s.hydration[page.PageID()] = hydration{url: url, xpathByID: tree.XPathMap}
	s.lastUsed = time.Now()
	return tree, nil
}

// close shuts the client and the browser, reporting the first error and
// attempting both.
func (s *session) close(ctx context.Context) error {
	var first error
	if s.client != nil {
		if err := s.client.Close(ctx); err != nil {
			first = err
		}
	}
	if s.browser != nil {
		if err := s.browser.Close(ctx); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// report is what a session looks like over the wire.
func (s *session) report(ctx context.Context) map[string]any {
	s.mu.Lock()
	created, lastUsed := s.created, s.lastUsed
	s.mu.Unlock()

	out := map[string]any{
		"session":   s.name,
		"created":   created.UTC().Format(time.RFC3339),
		"last_used": lastUsed.UTC().Format(time.RFC3339),
	}
	context, err := s.browser.Context()
	if err != nil {
		out["browser"] = "unavailable"
		return out
	}
	pages, err := context.Pages(ctx)
	if err != nil {
		out["browser"] = "unavailable"
		return out
	}
	urls := make([]string, 0, len(pages))
	for _, page := range pages {
		url, err := page.URL(ctx)
		if err != nil {
			continue
		}
		urls = append(urls, url)
	}
	out["browser"] = "up"
	out["pages"] = urls
	return out
}
