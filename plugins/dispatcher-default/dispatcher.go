// Package dispatcher is the default action dispatcher: it binds the action
// plugins to a mapper's handle map and wraps every action with a before/after
// page diff, so callers receive only what changed — the delta-only response that
// keeps token use low after the first page read.
package dispatcher

import (
	"context"
	"fmt"
	"strings"

	"agentbrowser/contracts"
	authPkg "agentbrowser/plugins/action-auth"
	clickPkg "agentbrowser/plugins/action-click"
	fillPkg "agentbrowser/plugins/action-fill"
	formPkg "agentbrowser/plugins/action-form"
	navigatePkg "agentbrowser/plugins/action-navigate"
)

// Dispatcher implements contracts.ActionDispatcher.
type Dispatcher struct {
	Mapper         contracts.PageMapper
	FillAction     *fillPkg.FillAction
	ClickAction    *clickPkg.ClickAction
	NavigateAction *navigatePkg.NavigateAction
	FormAction     *formPkg.FormAction
	AuthAction     *authPkg.AuthAction
}

// New wires the action plugins to a handle map (from a mapper) so refs resolve.
func New(handleMap map[string]string, m contracts.PageMapper) *Dispatcher {
	return &Dispatcher{
		Mapper:         m,
		FillAction:     &fillPkg.FillAction{HandleMap: handleMap},
		ClickAction:    &clickPkg.ClickAction{HandleMap: handleMap},
		NavigateAction: &navigatePkg.NavigateAction{},
		FormAction:     &formPkg.FormAction{HandleMap: handleMap},
		AuthAction:     &authPkg.AuthAction{},
	}
}

// withDelta runs an action and attaches the page delta it produced.
func (d *Dispatcher) withDelta(ctx context.Context, tab contracts.Tab, action func() (contracts.ActionResult, error)) (contracts.ActionResult, error) {
	var before contracts.PageState
	if d.Mapper != nil {
		before, _ = d.Mapper.Map(ctx, tab)
	}
	res, err := action()
	if err == nil && res.OK && d.Mapper != nil {
		if after, aerr := d.Mapper.Map(ctx, tab); aerr == nil {
			delta := d.Mapper.Diff(before, after)
			res.Delta = &delta
		}
	}
	return res, err
}

// Fill implements contracts.ActionDispatcher.Fill.
func (d *Dispatcher) Fill(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
	return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
		return d.FillAction.Fill(ctx, tab, handle, value)
	})
}

// Click implements contracts.ActionDispatcher.Click.
func (d *Dispatcher) Click(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
		return d.ClickAction.Click(ctx, tab, handle)
	})
}

// Navigate implements contracts.ActionDispatcher.Navigate.
func (d *Dispatcher) Navigate(ctx context.Context, tab contracts.Tab, url string) (contracts.ActionResult, error) {
	return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
		return d.NavigateAction.Navigate(ctx, tab, url)
	})
}

// Select implements contracts.ActionDispatcher.Select.
func (d *Dispatcher) Select(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
	return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
		return d.FormAction.Select(ctx, tab, handle, value)
	})
}

// Check implements contracts.ActionDispatcher.Check.
func (d *Dispatcher) Check(ctx context.Context, tab contracts.Tab, handle string, checked bool) (contracts.ActionResult, error) {
	return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
		return d.FormAction.Check(ctx, tab, handle, checked)
	})
}

// Upload implements contracts.ActionDispatcher.Upload.
func (d *Dispatcher) Upload(ctx context.Context, tab contracts.Tab, handle string, path string) (contracts.ActionResult, error) {
	return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
		return d.FormAction.Upload(ctx, tab, handle, path)
	})
}

// Submit implements contracts.ActionDispatcher.Submit.
func (d *Dispatcher) Submit(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	return d.withDelta(ctx, tab, func() (contracts.ActionResult, error) {
		return d.FormAction.Submit(ctx, tab, handle)
	})
}

// Eval runs a JavaScript expression and returns its value.
func (d *Dispatcher) Eval(ctx context.Context, tab contracts.Tab, script string) (string, error) {
	return tab.Eval(ctx, script)
}

// Extract pulls named fields out of the page by CSS selector, returning JSON.
// This is the deterministic (no-LLM) half of structured extraction.
func (d *Dispatcher) Extract(ctx context.Context, tab contracts.Tab, fieldsJSON string) (string, error) {
	js := fmt.Sprintf(`() => {
		const f = %s; const o = {};
		for (const k in f) {
			const el = document.querySelector(f[k]);
			o[k] = el ? ((el.value !== undefined && el.value !== '') ? el.value : (el.textContent || '')).trim() : null;
		}
		return JSON.stringify(o);
	}`, fieldsJSON)
	return tab.Eval(ctx, js)
}

// Assert evaluates a JavaScript condition and reports PASS or FAIL.
func (d *Dispatcher) Assert(ctx context.Context, tab contracts.Tab, condition string) (contracts.ActionResult, error) {
	js := fmt.Sprintf(`() => ( %s ) ? "1" : "0"`, condition)
	out, err := tab.Eval(ctx, js)
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	if strings.TrimSpace(out) == "1" {
		return contracts.ActionResult{OK: true, Message: "PASS"}, nil
	}
	return contracts.ActionResult{OK: false, Message: "FAIL"}, nil
}

// TOTP generates a 2FA code from a base32 secret.
func (d *Dispatcher) TOTP(secret string) (string, error) {
	if d.AuthAction == nil {
		return "", fmt.Errorf("auth action not configured")
	}
	return d.AuthAction.TOTP(secret)
}
