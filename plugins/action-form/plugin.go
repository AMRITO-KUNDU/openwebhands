// Package form implements the form-control actions: select, check, upload and
// submit. It follows the same shape as the other action plugins.
package form

import (
	"context"
	"fmt"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"openwebhands/contracts"
	browser "openwebhands/plugins/browser-lightpanda"
)

// FormAction implements the form-control actions using go-rod.
type FormAction struct {
	HandleMap map[string]string // handle -> XPath / "ax:role|name" / PinchTab ref
}

func (a *FormAction) resolve(ctx context.Context, tab contracts.Tab, handle string) (*rod.Element, error) {
	lt, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return nil, fmt.Errorf("tab is not a LightpandaTab")
	}
	identifier, ok := a.HandleMap[handle]
	if !ok {
		return nil, fmt.Errorf("handle not found")
	}
	if err := lt.Ensure(ctx); err != nil {
		return nil, err
	}
	el, err := lt.ResolveElement(ctx, identifier)
	if err != nil {
		return nil, err
	}
	// Wait for actionability: a not-yet-ready control should not fail the action.
	if err := el.WaitVisible(); err != nil {
		return nil, err
	}
	if err := el.WaitEnabled(); err != nil {
		return nil, err
	}
	return el, nil
}

// Select selects an option in a <select> by visible text, then by value.
func (a *FormAction) Select(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
	el, err := a.resolve(ctx, tab, handle)
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	if err := el.Select([]string{value}, true, rod.SelectorTypeText); err == nil {
		return contracts.ActionResult{OK: true, Message: "selected " + value}, nil
	}
	if err := el.Select([]string{fmt.Sprintf(`[value=%q]`, value)}, true, rod.SelectorTypeCSSSector); err == nil {
		return contracts.ActionResult{OK: true, Message: "selected " + value}, nil
	}
	return contracts.ActionResult{OK: false, Message: "option not found: " + value}, nil
}

// Check sets a checkbox or radio to the desired state.
func (a *FormAction) Check(ctx context.Context, tab contracts.Tab, handle string, checked bool) (contracts.ActionResult, error) {
	el, err := a.resolve(ctx, tab, handle)
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	if cur, err := el.Property("checked"); err == nil && cur.Bool() == checked {
		return contracts.ActionResult{OK: true, Message: "already set"}, nil
	}
	if err := el.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	state := "checked"
	if !checked {
		state = "unchecked"
	}
	return contracts.ActionResult{OK: true, Message: state}, nil
}

// Upload sets files on a file input.
func (a *FormAction) Upload(ctx context.Context, tab contracts.Tab, handle string, path string) (contracts.ActionResult, error) {
	el, err := a.resolve(ctx, tab, handle)
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	if err := el.SetFiles([]string{path}); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	return contracts.ActionResult{OK: true, Message: "uploaded " + path}, nil
}

// Submit submits the form containing the element.
func (a *FormAction) Submit(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	el, err := a.resolve(ctx, tab, handle)
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	res, err := el.Eval("() => { if (this.form) { this.form.requestSubmit(); return true; } return false; }")
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	if res == nil || !res.Value.Bool() {
		return contracts.ActionResult{OK: false, Message: "no form to submit"}, nil
	}
	return contracts.ActionResult{OK: true, Message: "submitted"}, nil
}
