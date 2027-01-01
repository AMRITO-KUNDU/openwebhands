package openwebhands

import (
	"context"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"time"
)

type BoundAction = contracts.BoundAction

// RunBoundAction is the shared transport entry point. The SDK adapts its strict
// locator to the provider's transport-neutral target interface.
func (p *Page) RunBoundAction(ctx context.Context, selector string, a BoundAction) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	return p.browser.actions.RunBound(ctx, boundLocator{p.Locator(selector)}, a)
}

type boundLocator struct{ l *PageLocator }

func (b boundLocator) Click(ctx context.Context, button string, count int) error {
	return b.l.AgentClick(ctx, button, count)
}
func (b boundLocator) Focus(ctx context.Context) error { return b.l.AgentFocus(ctx) }
func (b boundLocator) Upload(ctx context.Context, files []string) error {
	return b.l.AgentUpload(ctx, files)
}
func (b boundLocator) Edit(ctx context.Context, value string, replace bool) error {
	return b.l.AgentEdit(ctx, value, replace)
}
func (b boundLocator) Press(ctx context.Context, key string) error { return b.l.AgentPress(ctx, key) }
func (b boundLocator) Hover(ctx context.Context) error             { return b.l.Hover(ctx, nil) }
func (b boundLocator) Check(ctx context.Context, want bool) error  { return b.l.AgentCheck(ctx, want) }
func (b boundLocator) ScrollIntoView(ctx context.Context) error    { return b.l.ScrollTo(ctx, nil) }
func (b boundLocator) Select(ctx context.Context, values []string, by string) error {
	return b.l.AgentSelect(ctx, values, by)
}
