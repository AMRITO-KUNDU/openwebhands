package main

import (
	"context"

	clickPkg "agentbrowser/plugins/action-click"
	fillPkg "agentbrowser/plugins/action-fill"
	formPkg "agentbrowser/plugins/action-form"
	navigatePkg "agentbrowser/plugins/action-navigate"
	"agentbrowser/contracts"
)

// Dispatcher implements contracts.ActionDispatcher. It wraps every action with a
// before/after page diff so callers receive only what changed — the delta-only
// response that keeps token use low after the first page read.
type Dispatcher struct {
	Mapper         contracts.PageMapper
	FillAction     *fillPkg.FillAction
	ClickAction    *clickPkg.ClickAction
	NavigateAction *navigatePkg.NavigateAction
	FormAction     *formPkg.FormAction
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
