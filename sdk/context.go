package openwebhands

// The context a page belongs to: its pages, its cookies, and the two things that
// are shared by every page on it — the clipboard and the domain policy.

import (
	"context"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

type Cookie = contracts.Cookie

// Cookies lists the browser's cookies.

func (c *BrowserContext) Cookies(ctx context.Context) ([]Cookie, error) {
	cookies, err := c.browser.inner.GetCookies(ctx)
	if err != nil {
		return nil, fmt.Errorf("cookies: %w", err)
	}
	return cookies, nil
}

// AddCookies applies cookies to the browser.

func (c *BrowserContext) AddCookies(ctx context.Context, cookies []Cookie) error {
	if len(cookies) == 0 {
		return nil
	}
	if err := c.browser.inner.SetCookies(ctx, cookies); err != nil {
		return fmt.Errorf("add cookies: %w", err)
	}
	return nil
}

// ClearCookies removes every cookie.

func (c *BrowserContext) ClearCookies(ctx context.Context) error {
	if err := c.browser.inner.ClearCookies(ctx); err != nil {
		return fmt.Errorf("clear cookies: %w", err)
	}
	return nil
}
