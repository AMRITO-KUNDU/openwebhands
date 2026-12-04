// Package form implements the form-control actions: select, check, upload and
// submit. It follows the same shape as the other action plugins.
package form

import (
	"context"
	"encoding/json"
	"fmt"

	"openwebhands/contracts"
)

// FormAction implements the form-control actions using go-rod.
type FormAction struct {
	HandleMap map[string]string // handle -> locator (XPath, "ax:role|name", or a deep path)
}

func (a *FormAction) resolve(ctx context.Context, tab contracts.Tab, handle string) (contracts.Actable, error) {
	identifier, ok := a.HandleMap[handle]
	if !ok {
		return nil, fmt.Errorf("handle not found")
	}
	if err := tab.Ensure(ctx); err != nil {
		return nil, err
	}
	el, err := tab.ResolveElement(ctx, identifier)
	if err != nil {
		return nil, err
	}
	// Wait for actionability: a not-yet-ready control should not fail the action.
	if err := el.WaitVisible(ctx); err != nil {
		return nil, err
	}
	if err := el.WaitEnabled(ctx); err != nil {
		return nil, err
	}
	return el, nil
}

// Select prefers an exact option value, then visible text. Text matching can be
// substring-based in browser drivers (for example, "en" may pick "French"), so
// every selection is read back before the action reports success.
func (a *FormAction) Select(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
	el, err := a.resolve(ctx, tab, handle)
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	valueSelector := fmt.Sprintf(`[value=%q]`, value)
	if err := el.Select(ctx, []string{valueSelector}, contracts.SelectorCSS); err == nil {
		ok, verifyErr := el.EvalBool(ctx, selectedOptionScript(value, contracts.SelectorCSS))
		if verifyErr != nil {
			return contracts.ActionResult{OK: false, Message: "selection could not be verified: " + verifyErr.Error()}, nil
		}
		if !ok {
			return contracts.ActionResult{OK: false, Message: "selected option did not match the requested value"}, nil
		}
		return contracts.ActionResult{OK: true, Message: "selected " + value}, nil
	}
	if err := el.Select(ctx, []string{value}, contracts.SelectorText); err == nil {
		ok, verifyErr := el.EvalBool(ctx, selectedOptionScript(value, contracts.SelectorText))
		if verifyErr != nil {
			return contracts.ActionResult{OK: false, Message: "selection could not be verified: " + verifyErr.Error()}, nil
		}
		if !ok {
			return contracts.ActionResult{OK: false, Message: "selected option did not match the requested text"}, nil
		}
		return contracts.ActionResult{OK: true, Message: "selected " + value}, nil
	}
	return contracts.ActionResult{OK: false, Message: "option not found: " + value}, nil
}

func selectedOptionScript(value string, by contracts.SelectorType) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "() => false"
	}
	if by == contracts.SelectorText {
		return "() => { const o = this.options && this.options[this.selectedIndex]; return !!o && o.textContent.trim().replace(/\\s+/g, ' ') === " + string(encoded) + "; }"
	}
	return "() => { const o = this.options && this.options[this.selectedIndex]; return !!o && o.value === " + string(encoded) + "; }"
}

// Check sets a checkbox or radio to the desired state.
func (a *FormAction) Check(ctx context.Context, tab contracts.Tab, handle string, checked bool) (contracts.ActionResult, error) {
	el, err := a.resolve(ctx, tab, handle)
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	if cur, err := el.Checked(ctx); err == nil && cur == checked {
		return contracts.ActionResult{OK: true, Message: "already set"}, nil
	}
	if err := el.Click(ctx); err != nil {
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
	if err := el.SetFiles(ctx, []string{path}); err != nil {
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
	ok, err := el.EvalBool(ctx, "() => { if (this.form) { this.form.requestSubmit(); return true; } return false; }")
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	if !ok {
		return contracts.ActionResult{OK: false, Message: "no form to submit"}, nil
	}
	return contracts.ActionResult{OK: true, Message: "submitted"}, nil
}
