package browser

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// Tabs: opening, listing, switching and closing, and following one that a click
// opened somewhere else.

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
	var target *CDPTab
	for _, t := range b.tabs {
		if t.id == id {
			target = t
			break
		}
	}
	b.mu.Unlock()
	if target == nil {
		return fmt.Errorf("no tab with id %q", id)
	}
	if err := target.Ensure(ctx); err != nil {
		return err
	}
	if err := (proto.PageBringToFront{}).Call(target.Page.Context(ctx)); err != nil {
		return fmt.Errorf("activate tab %q: %w", id, err)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if target.closed {
		return fmt.Errorf("tab %q is closed", id)
	}
	b.current = target
	return nil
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
