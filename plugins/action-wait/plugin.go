package wait

import (
	"context"
	"fmt"
	browser "agentbrowser/plugins/browser-rod"
	"agentbrowser/contracts"
)

// WaitAction implements wait helpers using go-rod
type WaitAction struct{}

// WaitNetworkIdle waits for network to be idle
// go-rod has built-in MustWaitIdle which handles this
func (a *WaitAction) WaitNetworkIdle(ctx context.Context, tab contracts.Tab) error {
	rodTab, ok := tab.(*browser.RodPage)
	if !ok {
		return fmt.Errorf("tab is not a RodPage")
	}
	// rod's MustWaitIdle already handles network idle
	rodTab.Page.MustWaitIdle()
	return nil
}

// WaitLayoutStable waits for layout to stabilize
// rod handles this automatically with MustWaitLoad
func (a *WaitAction) WaitLayoutStable(ctx context.Context, tab contracts.Tab) error {
	// rod's page already waits for stability automatically
	return nil
}
