package main

import (
	"context"
	"agentbrowser/contracts"
	fillPkg "agentbrowser/plugins/action-fill"
	clickPkg "agentbrowser/plugins/action-click"
	navigatePkg "agentbrowser/plugins/action-navigate"
	browser "agentbrowser/plugins/browser-lightpanda"
)

// Dispatcher implements contracts.ActionDispatcher interface
type Dispatcher struct {
	FillAction     *fillPkg.FillAction
	ClickAction    *clickPkg.ClickAction
	NavigateAction *navigatePkg.NavigateAction
}

// Fill implements contracts.ActionDispatcher.Fill
func (d *Dispatcher) Fill(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
	lightpandaTab, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return contracts.ActionResult{OK: false, Message: "tab is not a LightpandaTab"}, nil
	}
	return d.FillAction.Fill(ctx, lightpandaTab, handle, value)
}

// Click implements contracts.ActionDispatcher.Click
func (d *Dispatcher) Click(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	lightpandaTab, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return contracts.ActionResult{OK: false, Message: "tab is not a LightpandaTab"}, nil
	}
	return d.ClickAction.Click(ctx, lightpandaTab, handle)
}

// Navigate implements contracts.ActionDispatcher.Navigate
func (d *Dispatcher) Navigate(ctx context.Context, tab contracts.Tab, url string) (contracts.ActionResult, error) {
	lightpandaTab, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return contracts.ActionResult{OK: false, Message: "tab is not a LightpandaTab"}, nil
	}
	return d.NavigateAction.Navigate(ctx, lightpandaTab, url)
}
