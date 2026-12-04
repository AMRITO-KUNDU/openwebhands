package browser

import (
	"context"
	"sync"
	"time"

	"fmt"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// Popups: the tab a click opens.
//
// A click can open a tab, and an agent that loses it reports the wrong page. This
// file is the whole mechanism — notice the window.open, take the target, adopt it
// as the agent's tab, and keep watching briefly for the ones that arrive late.

// popupAttachContext exposes the operation context as a value for CDP calls,
// while its cancellation tree remains rooted in the long-lived browser context.
// Rod uses the same Browser context both for an attach request and for the Page
// it constructs, so passing a deadline context directly would poison that Page.
type popupAttachContext struct {
	context.Context
	mu      sync.RWMutex
	request context.Context
}

func (c *popupAttachContext) clearRequest() {
	c.mu.Lock()
	c.request = nil
	c.mu.Unlock()
}

func (t *CDPTab) cancelLatePopupWatch() {
	t.popupMu.Lock()
	cancel := t.popupWatchCancel
	t.popupGeneration++
	t.popupWatchCancel = nil
	t.popupWatchDone = nil
	t.popupPendingTarget = ""
	t.popupGraceWaited = false
	t.popupMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func isPopupCandidate(info *proto.TargetTargetInfo, contextID proto.BrowserBrowserContextID, openerID proto.TargetTargetID, seen map[string]bool) bool {
	return info != nil && info.Type == proto.TargetTargetInfoTypePage &&
		info.BrowserContextID == contextID && info.OpenerID != "" && info.OpenerID == openerID &&
		!seen[string(info.TargetID)]
}

func (t *CDPTab) startLatePopupWatch(client *rod.Browser, contextID proto.BrowserBrowserContextID, openerID proto.TargetTargetID, before []string) {
	if client == nil || openerID == "" {
		return
	}
	watchCtx, cancel := context.WithTimeout(context.Background(), latePopupWatchTimeout)
	done := make(chan struct{})
	seen := make(map[string]bool, len(before))
	for _, id := range before {
		seen[id] = true
	}
	t.popupMu.Lock()
	if t.popupWatchCancel != nil {
		t.popupWatchCancel()
	}
	t.popupGeneration++
	generation := t.popupGeneration
	t.popupWatchDone = done
	t.popupWatchCancel = cancel
	t.popupPendingTarget = ""
	t.popupGraceWaited = false
	t.popupMu.Unlock()

	go func() {
		defer close(done)
		defer cancel()
		defer func() {
			t.popupMu.Lock()
			if t.popupGeneration == generation {
				t.popupWatchCancel = nil
				t.popupWatchDone = nil
			}
			t.popupMu.Unlock()
		}()

		// This bounded watcher outlives the click briefly so a delayed window.open
		// can be adopted on the next request instead of holding the click open.
		watchClient := client.Context(watchCtx)
		events := watchClient.Event()
		remember := func(info *proto.TargetTargetInfo) bool {
			if !isPopupCandidate(info, contextID, openerID, seen) {
				return false
			}
			t.browser.mu.Lock()
			closed := t.closed
			t.browser.mu.Unlock()
			if closed {
				return true
			}
			t.popupMu.Lock()
			if t.popupGeneration == generation && t.popupPendingTarget == "" {
				t.popupPendingTarget = info.TargetID
				if t.popupWatchCancel != nil {
					t.popupWatchCancel()
				}
			}
			t.popupMu.Unlock()
			return true
		}
		if targets, err := (proto.TargetGetTargets{}).Call(watchClient); err == nil {
			for _, info := range targets.TargetInfos {
				if remember(info) {
					return
				}
			}
		}
		for {
			select {
			case <-watchCtx.Done():
				return
			case message, ok := <-events:
				if !ok {
					return
				}
				var created proto.TargetTargetCreated
				if message.Load(&created) && remember(created.TargetInfo) {
					return
				}
			}
		}
	}()
}

func (t *CDPTab) takePendingPopup(ctx context.Context) (proto.TargetTargetID, error) {
	t.popupMu.Lock()
	done := t.popupWatchDone
	wait := done != nil && !t.popupGraceWaited
	if wait {
		t.popupGraceWaited = true
	}
	target := t.popupPendingTarget
	if target != "" {
		t.popupPendingTarget = ""
	}
	t.popupMu.Unlock()
	if target != "" || !wait {
		return target, nil
	}
	timer := time.NewTimer(latePopupAdoptionGrace)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-done:
	case <-timer.C:
	}
	t.popupMu.Lock()
	target = t.popupPendingTarget
	if target != "" {
		t.popupPendingTarget = ""
	}
	t.popupMu.Unlock()
	return target, nil
}

func (t *CDPTab) attachPopup(ctx context.Context, targetID proto.TargetTargetID) (*rod.Page, error) {
	t.browser.mu.Lock()
	if t.closed {
		t.browser.mu.Unlock()
		return nil, fmt.Errorf("tab is closed")
	}
	pageBrowser := t.browser.client
	if t.isolated {
		pageBrowser = t.contextBrowser
	}
	t.browser.mu.Unlock()
	if pageBrowser == nil {
		return nil, fmt.Errorf("browser is not connected")
	}
	// Rod derives both the attach call and Page lifetime from Browser.GetContext.
	// This wrapper routes CDP calls through ctx but keeps Done rooted in the
	// browser context; clear the request value before handing the Page back.
	attachCtx := &popupAttachContext{Context: pageBrowser.GetContext(), request: ctx}
	defer attachCtx.clearRequest()
	return pageBrowser.Context(attachCtx).PageFromTarget(targetID)
}

func (t *CDPTab) popupTargetExists(ctx context.Context, targetID proto.TargetTargetID) (bool, error) {
	t.browser.mu.Lock()
	client := t.browser.client
	t.browser.mu.Unlock()
	if client == nil {
		return false, fmt.Errorf("browser is not connected")
	}
	targets, err := (proto.TargetGetTargets{}).Call(client.Context(ctx))
	if err != nil {
		return false, err
	}
	for _, target := range targets.TargetInfos {
		if target.TargetID == targetID {
			return true, nil
		}
	}
	return false, nil
}

func (t *CDPTab) adoptPendingPopup(ctx context.Context) error {
	targetID, err := t.takePendingPopup(ctx)
	if err != nil || targetID == "" {
		return err
	}
	page, err := t.attachPopup(ctx, targetID)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if exists, checkErr := t.popupTargetExists(ctx, targetID); checkErr == nil && !exists {
			// The popup may have closed between discovery and attachment. Keep the
			// original page active instead of failing the caller's unrelated action.
			return nil
		}
		return fmt.Errorf("adopting popup target: %w", err)
	}
	t.browser.mu.Lock()
	if t.closed {
		t.browser.mu.Unlock()
		_ = page.Close()
		return fmt.Errorf("tab is closed")
	}
	t.fallbackPage = t.Page
	t.Page = page
	t.browser.mu.Unlock()
	t.mu.Lock()
	t.genSeen = false
	t.mu.Unlock()
	t.startWatchers()
	return nil
}

func (t *CDPTab) restoreClosedPopup(ctx context.Context) error {
	t.browser.mu.Lock()
	page, fallback := t.Page, t.fallbackPage
	closed := t.closed
	t.browser.mu.Unlock()
	if closed || page == nil || fallback == nil {
		return nil
	}

	stale := page.GetContext().Err() != nil
	if !stale {
		exists, err := t.popupTargetExists(ctx, page.TargetID)
		if err != nil {
			return err
		}
		stale = !exists
	}
	if !stale {
		return nil
	}

	restored := false
	t.browser.mu.Lock()
	if t.Page == page && t.fallbackPage == fallback {
		if fallback.GetContext().Err() == nil {
			t.Page = fallback
		} else {
			t.Page = nil
		}
		t.fallbackPage = nil
		restored = true
	}
	t.browser.mu.Unlock()
	if restored {
		t.mu.Lock()
		t.genSeen = false
		t.mu.Unlock()
	}
	return nil
}

// LatePopupPending reports whether the bounded watcher is still checking for a
// window opened asynchronously by the last click.
func (t *CDPTab) LatePopupPending() bool {
	t.popupMu.Lock()
	defer t.popupMu.Unlock()
	return t.popupWatchDone != nil || t.popupPendingTarget != ""
}
