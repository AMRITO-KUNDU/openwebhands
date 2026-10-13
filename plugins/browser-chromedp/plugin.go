package browser

import (
	"context"
	"fmt"
	"github.com/chromedp/chromedp"
	"agentbrowser/contracts"
)

type ChromedpBrowser struct {
	allocCtx context.Context
	ctx      context.Context
	cancel   context.CancelFunc
	tab      *ChromedpTab
}

func (b *ChromedpBrowser) Launch(ctx context.Context, cfg contracts.LaunchConfig) error {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", cfg.Headless),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("hide-scrollbars", true),
		chromedp.Flag("no-sandbox", true),
	)
	if cfg.UserDataDir != "" {
		opts = append(opts, chromedp.UserDataDir(cfg.UserDataDir))
	}
	if cfg.ExecPath != "" {
		opts = append(opts, chromedp.ExecPath(cfg.ExecPath))
	}
	b.allocCtx, _ = chromedp.NewExecAllocator(ctx, opts...)
	b.ctx, b.cancel = chromedp.NewContext(b.allocCtx)
	// Run a no-op action to initialize the browser
	return chromedp.Do(b.ctx)
}

func (b *ChromedpBrowser) NewTab(ctx context.Context) (contracts.Tab, error) {
	tabCtx, _ := chromedp.NewContext(b.ctx)
	b.tab = &ChromedpTab{Ctx: tabCtx, id: fmt.Sprintf("tab-%d", 1)}
	return b.tab, nil
}

func (b *ChromedpBrowser) Tabs(ctx context.Context) ([]contracts.Tab, error) {
	return []contracts.Tab{b.tab}, nil
}

func (b *ChromedpBrowser) SendCDP(ctx context.Context, tab contracts.Tab, method string, params any) (any, error) {
	return nil, nil // v1: not implemented; use typed CDP commands directly
}

func (b *ChromedpBrowser) Close(ctx context.Context) error {
	if b.cancel != nil { b.cancel() }
	return nil
}

type ChromedpTab struct {
	Ctx context.Context
	id  string
}

func (t *ChromedpTab) ID() string { return t.id }

func (t *ChromedpTab) Context() context.Context { return t.Ctx }

func (t *ChromedpTab) Navigate(ctx context.Context, url string) error {
	_, err := chromedp.Run(t.Ctx, chromedp.Navigate(url))
	return err
}

func (t *ChromedpTab) URL(ctx context.Context) (string, error) {
	return chromedp.Run(t.Ctx, chromedp.Location())
}

func (t *ChromedpTab) Close(ctx context.Context) error { return nil }
