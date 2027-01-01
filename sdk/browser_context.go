package openwebhands

import (
	"context"
	"errors"
	"fmt"
)

// BrowserContext is the browser's one context: the pages, and which of them is
// active. It is Playwright's shape, which is what Client v4 exposes.
type BrowserContext struct {
	browser *Browser
}

// Pages lists the open pages, opening one if the browser has none.
func (c *BrowserContext) Pages(ctx context.Context) ([]*Page, error) {
	if c == nil || c.browser == nil {
		return nil, errors.New("nil browser context")
	}
	pages, err := c.browser.pagesNow(ctx)
	if err != nil {
		return nil, err
	}
	if len(pages) == 0 {
		p, err := c.browser.newPage(ctx)
		if err != nil {
			return nil, err
		}
		return []*Page{p}, nil
	}
	return pages, nil
}

// NewPage opens another page and makes it active.
func (c *BrowserContext) NewPage(ctx context.Context) (*Page, error) {
	if c == nil || c.browser == nil {
		return nil, errors.New("nil browser context")
	}
	return c.browser.newPage(ctx)
}

// ActivePage returns the page a Client call targets by default.
func (c *BrowserContext) ActivePage(ctx context.Context) (*Page, error) {
	if c == nil || c.browser == nil {
		return nil, errors.New("nil browser context")
	}
	return c.browser.activePage(ctx)
}

// SetActivePage changes which page is active.
func (c *BrowserContext) SetActivePage(ctx context.Context, page *Page) error {
	if c == nil || c.browser == nil {
		return errors.New("nil browser context")
	}
	if page == nil {
		return fmt.Errorf("set active page: nil page")
	}
	if page.browser != c.browser {
		return fmt.Errorf("set active page: page belongs to a different browser")
	}
	if err := c.browser.inner.SwitchTab(ctx, page.PageID()); err != nil {
		return err
	}
	c.browser.mu.Lock()
	c.browser.active = page
	c.browser.mu.Unlock()
	return nil
}

// Close closes every page in the context.
func (c *BrowserContext) Close(ctx context.Context) error {
	pages, err := c.Pages(ctx)
	if err != nil {
		return err
	}
	for _, p := range pages {
		if err := p.Close(ctx); err != nil {
			return err
		}
	}
	return nil
}
