package fill

import (
	"context"

	"openwebhands/contracts"
)

// FillAction implements contracts.ActionDispatcher.Fill using go-rod.
type FillAction struct {
	HandleMap map[string]string // handle -> XPath / "ax:role|name" / PinchTab ref
}

// Fill fills an element identified by handle with the given value.
func (a *FillAction) Fill(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
	identifier, ok := a.HandleMap[handle]
	if !ok {
		return contracts.ActionResult{OK: false, Message: "handle not found"}, nil
	}

	if err := tab.Ensure(ctx); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	err := tab.Act(ctx, identifier, func(el contracts.Actable) error {
		if err := el.Focus(ctx); err != nil {
			return err
		}
		return el.Input(ctx, value)
	})
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	return contracts.ActionResult{OK: true, Message: "filled"}, nil
}
