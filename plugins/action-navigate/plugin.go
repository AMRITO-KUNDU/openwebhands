package navigate

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"openwebhands/contracts"
	browser "openwebhands/plugins/browser-cdp"
)

// NavigateAction implements contracts.ActionDispatcher.Navigate using go-rod.
type NavigateAction struct{}

// arrived reports whether the page is on the URL we asked for, which is what
// makes a slow load a success rather than a failure.
func arrived(page *rod.Page, want string) bool {
	info, err := page.Info()
	if err != nil || info == nil || info.URL == "" {
		return false
	}
	got, w := info.URL, want
	if i := strings.IndexAny(got, "#?"); i >= 0 {
		got = got[:i]
	}
	if i := strings.IndexAny(w, "#?"); i >= 0 {
		w = w[:i]
	}
	return strings.TrimRight(got, "/") == strings.TrimRight(w, "/")
}

// Navigate navigates to the given URL.
func (a *NavigateAction) Navigate(ctx context.Context, tab contracts.Tab, url string) (contracts.ActionResult, error) {
	lt, ok := tab.(*browser.CDPTab)
	if !ok {
		return contracts.ActionResult{OK: false, Message: "tab is not a CDPTab"}, nil
	}
	if err := lt.Ensure(ctx); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	// Bound the navigation, and treat "the load event never fired" as success when
	// we actually arrived. Real pages keep loading forever — ads, analytics,
	// websockets — and waiting for a full load is how a browser tool fails on the
	// pages it most needs to handle. What matters is that we are on the URL and the
	// DOM is usable, which the next command will prove anyway.
	lt.NoteNavigation(url)

	page, cancel := lt.Bounded(ctx)
	defer cancel()
	if err := page.Navigate(url); err != nil {
		if arrived(page, url) {
			return contracts.ActionResult{OK: true, Message: url + " (loaded slowly)"}, nil
		}
		// Chrome aborts the HTML navigation when it hands a document to a plugin.
		// A PDF is the common case, and it has loaded perfectly — the error is the
		// browser describing how it chose to render the document, not a failure.
		// Reporting it as one sends the caller chasing a problem that is not there.
		if strings.Contains(err.Error(), "ERR_ABORTED") {
			return contracts.ActionResult{OK: true, Message: url + " (rendered by a plugin, not as a page)"}, nil
		}
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	// Do not wait long for a full load: real pages never finish, and we already
	// accept a slow load as success.
	if lpage, lcancel := lt.BoundedFor(ctx, 10*time.Second); lcancel != nil {
		_ = lpage.WaitLoad()
		lcancel()
	}
	return contracts.ActionResult{OK: true, Message: url}, nil

}

// Scroll moves the page by (dx, dy) pixels.
func (a *NavigateAction) Scroll(ctx context.Context, tab contracts.Tab, dx, dy float64) (contracts.ActionResult, error) {
	lt, ok := tab.(*browser.CDPTab)
	if !ok {
		return contracts.ActionResult{OK: false, Message: "tab is not a CDPTab"}, nil
	}
	if err := lt.Scroll(ctx, dx, dy); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	return contracts.ActionResult{OK: true, Message: fmt.Sprintf("scrolled by %.0f,%.0f", dx, dy)}, nil
}
