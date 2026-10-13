package click

import (
	"context"
	"fmt"
	"github.com/chromedp/chromedp"
	browser "agentbrowser/plugins/browser-chromedp"
	"agentbrowser/contracts"
)

type ClickAction struct {
	HandleMap map[string]int64
}

func (a *ClickAction) Click(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	ct := tab.(*browser.ChromedpTab)
	nodeID, ok := a.HandleMap[handle]
	if !ok { return contracts.ActionResult{OK: false, Message: "handle not found"}, nil }

	// Click the element using nodeId selector
	err := chromedp.Do(ct.Ctx,
		chromedp.Click(fmt.Sprintf("nodeId(%d)", nodeID)),
	)
	if err != nil { return contracts.ActionResult{OK: false, Message: err.Error()}, err }
	return contracts.ActionResult{OK: true, Message: "clicked"}, nil
}
