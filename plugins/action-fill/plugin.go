package fill

import (
	"context"
	"fmt"
	"github.com/chromedp/chromedp"
	browser "agentbrowser/plugins/browser-chromedp"
	"agentbrowser/contracts"
)

type FillAction struct {
	HandleMap map[string]int64
}

func (a *FillAction) Fill(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
	ct := tab.(*browser.ChromedpTab)
	nodeID, ok := a.HandleMap[handle]
	if !ok { return contracts.ActionResult{OK: false, Message: "handle not found"}, nil }

	// Use CSS selector to find by a custom attribute or use nodeId
	// For now, we'll use a simple approach: focus and send keys
	err := chromedp.Do(ct.Ctx,
		chromedp.Focus(fmt.Sprintf("nodeId(%d)", nodeID)),
		chromedp.SendKeys(fmt.Sprintf("nodeId(%d)", nodeID), value),
	)
	if err != nil { return contracts.ActionResult{OK: false, Message: err.Error()}, err }
	return contracts.ActionResult{OK: true, Message: "filled"}, nil
}
