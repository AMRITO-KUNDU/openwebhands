package navigate

import (
	"context"
	browser "agentbrowser/plugins/browser-lightpanda"
	"agentbrowser/contracts"
)

// NavigateAction implements contracts.ActionDispatcher.Navigate using go-rod
type NavigateAction struct{}

// Navigate navigates to the given URL with auto-wait
func (a *NavigateAction) Navigate(ctx context.Context, tab contracts.Tab, url string) (contracts.ActionResult, error) {
	lightpandaTab, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return contracts.ActionResult{OK: false, Message: "tab is not a LightpandaTab"}, nil
	}

	// Navigate with auto-wait for page load
	lightpandaTab.Page.MustNavigate(url).MustWaitLoad()

	return contracts.ActionResult{OK: true, Message: url}, nil
}
