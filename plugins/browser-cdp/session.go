package browser

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-rod/rod/lib/proto"
	"openwebhands/contracts"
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

// WaitDownload arms the download catcher, runs trigger (normally a click), and
// returns the file the page produced.
//
// A page that answers with a file instead of a page is otherwise a dead end: the
// click appears to do nothing, because what it produced never became a page. This
// is the shape of a receipt, a statement or an export — the shopping case.
func (b *CDPBrowser) WaitDownload(ctx context.Context, dir string, trigger func() error) (contracts.Download, error) {
	if err := b.connect(ctx); err != nil {
		return contracts.Download{}, err
	}
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "openwebhands-downloads")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return contracts.Download{}, fmt.Errorf("download dir: %w", err)
	}

	wait := b.client.WaitDownload(dir)

	// Trigger first, then wait: the catcher is armed by the call above, and the
	// download may begin before the click returns.
	if err := trigger(); err != nil {
		// A navigation that turns into a download can surface as an error here;
		// the download may still be on its way, so keep waiting.
		_ = err
	}

	done := make(chan *proto.PageDownloadWillBegin, 1)
	go func() { done <- wait() }()

	select {
	case info := <-done:
		if info == nil {
			return contracts.Download{}, fmt.Errorf("nothing downloaded — did the target produce a file?")
		}
		path := filepath.Join(dir, info.GUID)
		var size int64
		if st, serr := os.Stat(path); serr == nil {
			size = st.Size()
		}
		name := info.SuggestedFilename
		if name == "" {
			name = info.GUID
		}
		// Name it what the page suggested. A UUID on disk is useless to a caller
		// who asked for "receipt.txt", and it is the caller who has to open it.
		if final := uniquePath(filepath.Join(dir, sanitizeName(name))); final != path {
			if rerr := os.Rename(path, final); rerr == nil {
				path = final
			}
		}
		return contracts.Download{Name: name, Path: path, URL: info.URL, Bytes: size}, nil
	case <-ctx.Done():
		return contracts.Download{}, fmt.Errorf("download did not finish: %w", ctx.Err())
	}
}
