package click

import (
	"context"
	"fmt"
	"github.com/go-rod/rod"
	browser "agentbrowser/plugins/browser-lightpanda"
	"agentbrowser/contracts"
)

// ClickAction implements contracts.ActionDispatcher.Click using go-rod
type ClickAction struct {
	HandleMap map[string]string // maps handle to XPath or PinchTab ref
}

// Click clicks an element identified by handle
func (a *ClickAction) Click(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	lightpandaTab, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return contracts.ActionResult{OK: false, Message: "tab is not a LightpandaTab"}, nil
	}

	// Get XPath or PinchTab ref from handle
	identifier, ok := a.HandleMap[handle]
	if !ok {
		return contracts.ActionResult{OK: false, Message: "handle not found"}, nil
	}

	// Try to find element by XPath
	var el *rod.Element
	
	// If identifier starts with "/", it's an XPath
	if len(identifier) > 0 && identifier[0] == '/' {
		el = lightpandaTab.Page.MustElementX(identifier)
	} else {
		// Otherwise, try as PinchTab ref using CSS selector (for future PinchTab integration)
		selector := fmt.Sprintf("[data-pinchtab-ref=\"%s\"]", identifier)
		el = lightpandaTab.Page.MustElement(selector)
	}

	if el == nil {
		return contracts.ActionResult{OK: false, Message: "element not found"}, nil
	}

	// Scroll to element and click
	el.MustScrollIntoView().MustClick()

	return contracts.ActionResult{OK: true, Message: "clicked"}, nil
}
