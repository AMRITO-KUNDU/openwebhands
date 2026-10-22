package wait

import (
	"context"
	"fmt"

	"openwebhands/contracts"
	browser "openwebhands/plugins/browser-cdp"
)

// WaitAction implements wait helpers using go-rod.
type WaitAction struct{}

// WaitNetworkIdle waits for the network to become idle. go-rod's MustWaitIdle
// already handles this.
func (a *WaitAction) WaitNetworkIdle(ctx context.Context, tab contracts.Tab) error {
	cdpTab, ok := tab.(*browser.CDPTab)
	if !ok {
		return fmt.Errorf("tab is not a CDPTab")
	}
	cdpTab.Page.MustWaitIdle()
	return nil
}

// WaitLayoutStable waits for layout to stabilize. rod handles this automatically
// with MustWaitLoad, so this is a no-op kept for interface symmetry.
func (a *WaitAction) WaitLayoutStable(ctx context.Context, tab contracts.Tab) error {
	return nil
}
