package wait

import (
	"context"
	"time"
	"github.com/chromedp/chromedp"
	browser "agentbrowser/plugins/browser-chromedp"
	"agentbrowser/contracts"
)

type WaitAction struct{}

func (a *WaitAction) WaitNetworkIdle(ctx context.Context, tab contracts.Tab, timeout time.Duration) error {
	ct := tab.(*browser.ChromedpTab)
	return chromedp.Do(ct.Ctx,
		chromedp.Sleep(500*time.Millisecond),
	)
}

func (a *WaitAction) WaitLayoutStable(ctx context.Context, tab contracts.Tab) error {
	return nil
}
