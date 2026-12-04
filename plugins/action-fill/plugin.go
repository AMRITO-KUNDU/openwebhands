package fill

import (
	"context"
	"encoding/json"
	"fmt"

	"openwebhands/contracts"
)

// FillAction implements contracts.ActionDispatcher.Fill using go-rod.
type FillAction struct {
	HandleMap map[string]string // handle -> locator (XPath, "ax:role|name", or a deep path)
}

// Fill fills an element identified by handle and verifies the resulting live
// control value. Input APIs can return without a framework-controlled field
// accepting the change, so a successful keystroke is not a successful fill.
func (a *FillAction) Fill(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
	identifier, ok := a.HandleMap[handle]
	if !ok {
		return contracts.ActionResult{OK: false, Message: "handle not found"}, nil
	}

	if err := tab.Ensure(ctx); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	var verified bool
	err := tab.Act(ctx, identifier, func(el contracts.Actable) error {
		if err := el.Focus(ctx); err != nil {
			return err
		}
		if err := el.Input(ctx, value); err != nil {
			return err
		}
		// Read the live value property, not the HTML attribute or the page outline:
		// frameworks commonly update the property without changing either one.
		// Contenteditable controls have no value property, so compare their text.
		script := verificationScript(value)
		var checkErr error
		verified, checkErr = el.EvalBool(ctx, script)
		return checkErr
	})
	if err != nil {
		// Do not include the requested value in diagnostics; it may be sensitive.
		return contracts.ActionResult{OK: false, Message: "fill could not be verified: " + err.Error()}, nil
	}
	if !verified {
		return contracts.ActionResult{OK: false, Message: "fill was not verified; the field value did not match"}, nil
	}
	return contracts.ActionResult{OK: true, Message: "filled and verified"}, nil
}

func verificationScript(value string) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		// Strings are always JSON-marshalable; keep a defensive failure rather than
		// generating executable source from an unescaped value.
		return "() => false /* " + fmt.Sprintf("marshal failed: %v", err) + " */"
	}
	return "() => { const actual = ('value' in this) ? this.value : this.innerText; return actual === " + string(encoded) + "; }"
}
