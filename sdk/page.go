package stagehand

import (
	"context"
	"time"

	"openwebhands/contracts"
)

// Page is the active tab, in the shape Stagehand's callers use: navigation and
// reading here, the AI-shaped methods on the Stagehand instance.
//
// The split is deliberate and matches Stagehand's note that act, extract and
// observe are called on the instance rather than the page: a page can be
// navigated without deciding anything, and a decision is not a page property.
type Page struct {
	s *Stagehand
}

// Goto navigates to a URL and waits for the document.
func (p *Page) Goto(ctx context.Context, url string) error {
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if err := p.s.readyLocked(); err != nil {
		return err
	}
	return p.s.tab.Navigate(ctx, url)
}

// URL is the current address.
func (p *Page) URL(ctx context.Context) (string, error) {
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if err := p.s.readyLocked(); err != nil {
		return "", err
	}
	return p.s.tab.URL(ctx)
}

// Title is the document title.
func (p *Page) Title(ctx context.Context) (string, error) {
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if err := p.s.readyLocked(); err != nil {
		return "", err
	}
	return p.s.tab.Title(ctx)
}

// Screenshot captures the page as PNG, optionally the whole scrollable page.
func (p *Page) Screenshot(ctx context.Context, fullPage bool) ([]byte, error) {
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if err := p.s.readyLocked(); err != nil {
		return nil, err
	}
	return p.s.tab.Screenshot(ctx, fullPage)
}

// Evaluate runs a JavaScript expression and returns its value as a string.
func (p *Page) Evaluate(ctx context.Context, js string) (string, error) {
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if err := p.s.readyLocked(); err != nil {
		return "", err
	}
	return p.s.tab.Eval(ctx, js)
}

// Back goes one entry back in history.
func (p *Page) Back(ctx context.Context) error {
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if err := p.s.readyLocked(); err != nil {
		return err
	}
	return p.s.tab.Back(ctx)
}

// Forward goes one entry forward in history.
func (p *Page) Forward(ctx context.Context) error {
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if err := p.s.readyLocked(); err != nil {
		return err
	}
	return p.s.tab.Forward(ctx)
}

// Reload reloads the document.
func (p *Page) Reload(ctx context.Context) error {
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if err := p.s.readyLocked(); err != nil {
		return err
	}
	return p.s.tab.Reload(ctx)
}

// WaitFor blocks until a JavaScript condition is truthy, or the timeout passes.
// It is the replacement for a fixed sleep: "wait for the row to appear" rather
// than "wait two seconds and hope".
func (p *Page) WaitFor(ctx context.Context, condition string, timeout time.Duration) error {
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if err := p.s.readyLocked(); err != nil {
		return err
	}
	if timeout <= 0 {
		timeout = p.s.opts.Timeout
	}
	return p.s.tab.WaitFor(ctx, condition, timeout)
}

// Snapshot is the page as it stands: elements, actions and readable text.
func (p *Page) Snapshot(ctx context.Context) (Snapshot, error) {
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if err := p.s.readyLocked(); err != nil {
		return Snapshot{}, err
	}
	return p.s.look(ctx, contracts.SnapshotOptions{})
}

// Act runs one Action. It is the deterministic path — no instruction, no model,
// just the selector and the method the caller already chose.
func (p *Page) Act(ctx context.Context, a Action) (*ActResult, error) {
	return p.s.ActAction(ctx, a)
}

// Observe is the instance method, reachable from the page for convenience.
func (p *Page) Observe(ctx context.Context, instruction string, opts ...ObserveOptions) ([]Action, error) {
	return p.s.Observe(ctx, instruction, opts...)
}
