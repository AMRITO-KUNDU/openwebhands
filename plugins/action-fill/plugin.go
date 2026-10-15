package fill

import (
	"context"

	browser "agentbrowser/plugins/browser-lightpanda"
	"agentbrowser/contracts"
)

// FillAction implements contracts.ActionDispatcher.Fill using go-rod.
type FillAction struct {
	HandleMap map[string]string // handle -> XPath / "ax:role|name" / PinchTab ref
}

// Fill fills an element identified by handle with the given value.
func (a *FillAction) Fill(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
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
	if err := el.Focus(); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	if err := el.Input(value); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	return contracts.ActionResult{OK: true, Message: "filled"}, nil
}
