package navigate

import (
	"context"
	"fmt"
	"strings"
	"time"

	"openwebhands/contracts"
)

// NavigateAction implements contracts.ActionDispatcher.Navigate using go-rod.
type NavigateAction struct{}

// Navigate navigates to the given URL.
//
// The bounded load lives in the driver: CDPTab.Navigate waits for the document
// rather than for the page to finish, because a real page never finishes and
// waiting for the load event is how a navigation becomes a hang. This used to
// reimplement that here, through the driver's own page type, which is why it had
// to know which driver it was talking to. It does not any more.
func (a *NavigateAction) Navigate(ctx context.Context, tab contracts.Tab, url string) (contracts.ActionResult, error) {
	if err := tab.Navigate(ctx, url); err != nil {
		// Chrome aborts the HTML navigation when it hands a document to a plugin.
		// A PDF is the common case, and it has loaded perfectly — the error is the
		// browser describing how it chose to render the document, not a failure.
		// Reporting it as one sends the caller chasing a problem that is not there.
		if strings.Contains(err.Error(), "ERR_ABORTED") {
			return contracts.ActionResult{OK: true,
				Message: url + " (rendered by a plugin, not as a page)"}, nil
		}
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	_ = tab.WaitLoad(ctx, 10*time.Second)
	_ = tab.WaitFor(ctx, "document.body !== null", 2*time.Second)
	return contracts.ActionResult{OK: true, Message: url}, nil
}

// Scroll moves the page by (dx, dy) pixels.
func (a *NavigateAction) Scroll(ctx context.Context, tab contracts.Tab, dx, dy float64) (contracts.ActionResult, error) {
	if err := tab.Scroll(ctx, dx, dy); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	return contracts.ActionResult{OK: true, Message: fmt.Sprintf("scrolled by %.0f,%.0f", dx, dy)}, nil
}
