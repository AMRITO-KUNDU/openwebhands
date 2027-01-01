package browser

import (
	"context"
	"fmt"
	"github.com/go-rod/rod/lib/proto"
	"strings"
	"sync/atomic"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// AttachExisting adopts the existing pages without navigating, creating a tab,
// or taking ownership of the user's browser.
func (b *CDPBrowser) AttachExisting(ctx context.Context) error {
	if err := b.connect(ctx); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	targets, err := (proto.TargetGetTargets{}).Call(b.client.Context(ctx))
	if err != nil {
		return err
	}
	for _, target := range targets.TargetInfos {
		if !attachableUserTarget(target) {
			continue
		}
		b.tabs = append(b.tabs, &CDPTab{id: fmt.Sprintf("tab-%d", atomic.AddInt64(&tabCounter, 1)), browser: b, existingTarget: target.TargetID, maxEvents: 500})
	}
	if len(b.tabs) > 0 {
		b.current = b.tabs[0]
	}
	return nil
}

func attachableUserTarget(target *proto.TargetTargetInfo) bool {
	if target == nil || target.Type != proto.TargetTargetInfoTypePage {
		return false
	}
	u := strings.ToLower(target.URL)
	return strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "file://") || u == "about:blank" || u == ""
}

func (t *CDPTab) lazyTargetInfo(ctx context.Context) (*proto.TargetTargetInfo, bool, error) {
	t.browser.mu.Lock()
	id, page, client, closed := t.existingTarget, t.Page, t.browser.client, t.closed
	t.browser.mu.Unlock()
	if id == "" || page != nil {
		return nil, false, nil
	}
	if closed {
		return nil, true, fmt.Errorf("tab is closed")
	}
	info, err := targetInfo(ctx, client, id)
	return info, true, err
}

func (t *CDPTab) AgentCDPURL(ctx context.Context) (string, error) {
	if err := t.Ensure(ctx); err != nil {
		return "", err
	}
	t.browser.mu.Lock()
	defer t.browser.mu.Unlock()
	if t.browser.cdpURL == "" {
		return "", fmt.Errorf("browser CDP endpoint unavailable")
	}
	return t.browser.cdpURL, nil
}

var _ contracts.Browser = (*CDPBrowser)(nil)
