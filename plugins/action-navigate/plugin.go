package navigate

import (
	"context"
	"github.com/chromedp/chromedp"
	browser "agentbrowser/plugins/browser-chromedp"
	"agentbrowser/contracts"
)

type NavigateAction struct{}

func (a *NavigateAction) Navigate(ctx context.Context, tab contracts.Tab, url string) (contracts.ActionResult, error) {
	ct := tab.(*browser.ChromedpTab)
	_, err := chromedp.Run(ct.Ctx, chromedp.Navigate(url))
	if err != nil { return contracts.ActionResult{OK: false, Message: err.Error()}, err }
	return contracts.ActionResult{OK: true, Message: url}, nil
}
