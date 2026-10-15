package navigate

import (
	"context"

	browser "agentbrowser/plugins/browser-lightpanda"
	"agentbrowser/contracts"
)

// NavigateAction implements contracts.ActionDispatcher.Navigate using go-rod.
type NavigateAction struct{}

// Navigate navigates to the given URL.
func (a *NavigateAction) Navigate(ctx context.Context, tab contracts.Tab, url string) (contracts.ActionResult, error) {
	lt, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return contracts.ActionResult{OK: false, Message: "tab is not a LightpandaTab"}, nil
	}
	if err := lt.Ensure(ctx); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	if err := lt.Page.Navigate(url); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	_ = lt.Page.WaitLoad()
	return contracts.ActionResult{OK: true, Message: url}, nil
}
