package wait

import (
	"context"
	"fmt"

	browser "agentbrowser/plugins/browser-lightpanda"
	"agentbrowser/contracts"
)

// WaitAction implements wait helpers using go-rod.
type WaitAction struct{}

// WaitNetworkIdle waits for the network to become idle. go-rod's MustWaitIdle
// already handles this.
func (a *WaitAction) WaitNetworkIdle(ctx context.Context, tab contracts.Tab) error {
	lightpandaTab, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return fmt.Errorf("tab is not a LightpandaTab")
	}
	lightpandaTab.Page.MustWaitIdle()
	return nil
}

// WaitLayoutStable waits for layout to stabilize. rod handles this automatically
// with MustWaitLoad, so this is a no-op kept for interface symmetry.
func (a *WaitAction) WaitLayoutStable(ctx context.Context, tab contracts.Tab) error {
	return nil
}
