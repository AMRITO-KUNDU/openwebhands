package browser

import (
	"context"
	"fmt"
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
	pages, err := b.client.Pages()
	if err != nil {
		return err
	}
	for _, p := range pages {
		if p == nil {
			continue
		}
		t := &CDPTab{id: fmt.Sprintf("tab-%d", atomic.AddInt64(&tabCounter, 1)), browser: b, Page: p, maxEvents: 500}
		t.installChangeWatch()
		t.startWatchers()
		b.tabs = append(b.tabs, t)
	}
	if len(b.tabs) > 0 {
		b.current = b.tabs[0]
	}
	return nil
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
