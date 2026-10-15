package click

import (
	"context"

	"github.com/go-rod/rod/lib/proto"
	browser "agentbrowser/plugins/browser-lightpanda"
	"agentbrowser/contracts"
)

// ClickAction implements contracts.ActionDispatcher.Click using go-rod.
type ClickAction struct {
	HandleMap map[string]string // handle -> XPath / "ax:role|name" / PinchTab ref
}

// Click clicks an element identified by handle.
func (a *ClickAction) Click(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	lt, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return contracts.ActionResult{OK: false, Message: "tab is not a LightpandaTab"}, nil
	}
	identifier, ok := a.HandleMap[handle]
	if !ok {
		return contracts.ActionResult{OK: false, Message: "handle not found"}, nil
	}

	if err := lt.Ensure(ctx); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	el, err := lt.ResolveElement(identifier)
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	if err := el.ScrollIntoView(); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	if err := el.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	return contracts.ActionResult{OK: true, Message: "clicked"}, nil
}
