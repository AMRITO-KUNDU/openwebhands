package main

import (
	"context"
	"agentbrowser/contracts"
	fillPkg "agentbrowser/plugins/action-fill"
	clickPkg "agentbrowser/plugins/action-click"
	navigatePkg "agentbrowser/plugins/action-navigate"
	browser "agentbrowser/plugins/browser-chromedp"
)

type Dispatcher struct {
	FillAction     *fillPkg.FillAction
	ClickAction    *clickPkg.ClickAction
	NavigateAction *navigatePkg.NavigateAction
}

func (d *Dispatcher) Fill(ctx context.Context, tab contracts.Tab, handle string, value string) (contracts.ActionResult, error) {
	ct := tab.(*browser.ChromedpTab)
	return d.FillAction.Fill(ctx, ct, handle, value)
}

func (d *Dispatcher) Click(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	ct := tab.(*browser.ChromedpTab)
	return d.ClickAction.Click(ctx, ct, handle)
}

func (d *Dispatcher) Navigate(ctx context.Context, tab contracts.Tab, url string) (contracts.ActionResult, error) {
	ct := tab.(*browser.ChromedpTab)
	return d.NavigateAction.Navigate(ctx, ct, url)
}
