package fill

import (
	"context"
	"fmt"
	"github.com/go-rod/rod"
	browser "agentbrowser/plugins/browser-lightpanda"
	"agentbrowser/contracts"
)

// FillAction implements contracts.ActionDispatcher.Fill using go-rod
type FillAction struct {
	HandleMap map[string]string // maps handle to XPath or PinchTab ref
}

// Fill fills an element identified by handle with the given value
// Uses XPath (from rod fallback) or PinchTab ref for element identification
func (a *FillAction) Fill(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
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

	// Focus and input the value
	el.MustFocus().MustInput(value)

	return contracts.ActionResult{OK: true, Message: "filled"}, nil
}
