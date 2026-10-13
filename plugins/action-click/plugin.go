package click

import (
	"context"
	"fmt"
	"github.com/go-rod/rod"
	browser "agentbrowser/plugins/browser-rod"
	"agentbrowser/contracts"
)

// ClickAction implements contracts.ActionDispatcher.Click using go-rod
type ClickAction struct {
	HandleMap map[string]string // maps handle to XPath or PinchTab ref
}

// Click clicks an element identified by handle
// Uses XPath (from rod fallback) or PinchTab ref for element identification
func (a *ClickAction) Click(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	rodTab, ok := tab.(*browser.RodPage)
	if !ok {
		return contracts.ActionResult{OK: false, Message: "tab is not a RodPage"}, nil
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
		el = rodTab.Page.MustElementX(identifier)
	} else {
		// Otherwise, try as PinchTab ref using CSS selector (for future PinchTab integration)
		selector := fmt.Sprintf("[data-pinchtab-ref=\"%s\"]", identifier)
		el = rodTab.Page.MustElement(selector)
	}

	if el == nil {
		return contracts.ActionResult{OK: false, Message: "element not found"}, nil
	}

	// Click the element with auto-wait
	el.MustClick()

	return contracts.ActionResult{OK: true, Message: "clicked"}, nil
}
