package browser

import (
	"context"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"

	"github.com/go-rod/rod/lib/proto"
)

// Downloads and cookies: the two things a page produces that outlive it.
//
// A receipt or an export arrives as a file, not as a page; a session is a set of
// cookies, not a tab. Both are kept here because they are about state that
// survives the navigation that created it.

// GetCookies returns all cookies visible to the browser.
func (b *CDPBrowser) GetCookies(ctx context.Context) ([]contracts.Cookie, error) {
	if err := b.connect(ctx); err != nil {
		return nil, err
	}
	cs, err := b.client.GetCookies()
	if err != nil {
		return nil, err
	}
	out := make([]contracts.Cookie, 0, len(cs))
	for _, c := range cs {
		out = append(out, contracts.Cookie{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   c.Domain,
			Path:     c.Path,
			Expires:  float64(c.Expires),
			HTTPOnly: c.HTTPOnly,
			Secure:   c.Secure,
		})
	}
	return out, nil
}

// SetCookies applies cookies to the browser.
func (b *CDPBrowser) SetCookies(ctx context.Context, cookies []contracts.Cookie) error {
	if err := b.connect(ctx); err != nil {
		return err
	}
	params := make([]*proto.NetworkCookieParam, 0, len(cookies))
	for _, c := range cookies {
		params = append(params, &proto.NetworkCookieParam{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   c.Domain,
			Path:     c.Path,
			HTTPOnly: c.HTTPOnly,
			Secure:   c.Secure,
			Expires:  proto.TimeSinceEpoch(c.Expires),
		})
	}
	return b.client.SetCookies(params)
}

func (b *CDPBrowser) ClearCookies(ctx context.Context) error {
	if err := b.connect(ctx); err != nil {
		return err
	}
	tabs, err := b.Tabs(ctx)
	if err != nil {
		return fmt.Errorf("clear cookies: %w", err)
	}
	if len(tabs) == 0 {
		tab, err := b.NewTab(ctx)
		if err != nil {
			return fmt.Errorf("clear cookies: open a page: %w", err)
		}
		tabs = []contracts.Tab{tab}
	}
	tab, ok := tabs[0].(*CDPTab)
	if !ok {
		return fmt.Errorf("clear cookies: unsupported tab type %T", tabs[0])
	}
	if _, err := tab.CallCDP(ctx, "Network.clearBrowserCookies", map[string]any{}); err != nil {
		return fmt.Errorf("clear cookies: %w", err)
	}
	return nil
}
