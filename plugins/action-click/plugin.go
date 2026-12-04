package click

import (
	"context"
	"fmt"
	"strings"
	"time"

	"openwebhands/contracts"
)

// ClickAction implements contracts.ActionDispatcher.Click using go-rod.
type ClickAction struct {
	HandleMap map[string]string // handle -> locator (XPath, "ax:role|name", or a deep path)
}

// Click clicks an element identified by handle.
func (a *ClickAction) Click(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	identifier, ok := a.HandleMap[handle]
	if !ok {
		return contracts.ActionResult{OK: false, Message: "handle not found"}, nil
	}

	if err := tab.Ensure(ctx); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	beforeURL, _ := tab.URL(ctx)
	// Remember what was open, so a page this click produces can be noticed.
	before := tab.PageIDs(ctx)

	err := tab.Act(ctx, identifier, func(el contracts.Actable) error {
		if err := el.ScrollIntoView(ctx); err != nil {
			return err
		}
		// Act has already waited for the element to receive the pointer, so an
		// element that is still covered never reaches here. ClickAt prefers the
		// centre and falls back to an interior point, so a link whose centre sits
		// under a sibling image still works — which is what a person does.
		return tab.ClickAt(ctx, el)
	})
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	// A click that opened a window leaves the caller on the old page otherwise —
	// the new one exists, but nothing points at it.
	if url, ok := tab.FollowNewPage(ctx, before); ok {
		waitForDocumentNavigation(ctx, tab, beforeURL, url)
		return contracts.ActionResult{OK: true, Message: "clicked — followed a new tab to " + url}, nil
	}
	afterURL, _ := tab.URL(ctx)
	waitForDocumentNavigation(ctx, tab, beforeURL, afterURL)
	if watcher, ok := tab.(interface{ LatePopupPending() bool }); ok && watcher.LatePopupPending() {
		return contracts.ActionResult{OK: true, Message: "clicked — checking briefly for a new tab"}, nil
	}
	return contracts.ActionResult{OK: true, Message: "clicked"}, nil
}

type loadWaiter interface {
	WaitLoad(context.Context, time.Duration) error
}

func withoutFragment(u string) string {
	if i := strings.IndexByte(u, '#'); i >= 0 {
		return u[:i]
	}
	return u
}

func waitForDocumentNavigation(ctx context.Context, tab contracts.Tab, before, after string) {
	// A same-document anchor does not produce a new load event. Waiting for one
	// there stalls indefinitely on pages that never reach readyState=complete.
	// For a real document URL change, wait briefly for the load event so the next
	// strict checkpoint observes the destination rather than the departing page.
	if before == "" || after == "" || withoutFragment(before) == withoutFragment(after) {
		return
	}
	if w, ok := tab.(loadWaiter); ok {
		_ = w.WaitLoad(ctx, 6*time.Second)
	}
	// A navigation event can precede the new document's body. Give the page a
	// bounded chance to finish constructing it before the caller verifies state.
	_ = tab.WaitFor(ctx, "document.body !== null", 2*time.Second)
}

// Drag drags an element by (dx, dy) pixels — for a slider, a drag handle, a
// sortable row or a drag-and-drop target.
func (a *ClickAction) Drag(ctx context.Context, tab contracts.Tab, handle string, dx, dy float64) (contracts.ActionResult, error) {
	identifier, ok := a.HandleMap[handle]
	if !ok {
		return contracts.ActionResult{OK: false, Message: "handle not found"}, nil
	}
	if err := tab.Ensure(ctx); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	if err := tab.Act(ctx, identifier, func(el contracts.Actable) error {
		return tab.Drag(ctx, el, dx, dy)
	}); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	return contracts.ActionResult{OK: true, Message: fmt.Sprintf("dragged by %.0f,%.0f", dx, dy)}, nil
}

// Hover moves the pointer over an element without pressing — for menus,
// tooltips and hover-only submenus.
func (a *ClickAction) Hover(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	identifier, ok := a.HandleMap[handle]
	if !ok {
		return contracts.ActionResult{OK: false, Message: "handle not found"}, nil
	}
	if err := tab.Ensure(ctx); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	if err := tab.ActLight(ctx, identifier, func(el contracts.Actable) error {
		return tab.Hover(ctx, el)
	}); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	return contracts.ActionResult{OK: true, Message: "hovered"}, nil
}

// Keys presses a key or a chord on the page.
func (a *ClickAction) Keys(ctx context.Context, tab contracts.Tab, spec string) (contracts.ActionResult, error) {
	if err := tab.Ensure(ctx); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	beforeURL, _ := tab.URL(ctx)
	if err := tab.Keys(ctx, spec); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	afterURL, _ := tab.URL(ctx)
	if beforeURL != "" && afterURL != "" && withoutFragment(beforeURL) != withoutFragment(afterURL) {
		waitForDocumentNavigation(ctx, tab, beforeURL, afterURL)
	} else if strings.EqualFold(strings.TrimSpace(spec), "enter") {
		// Enter is commonly the submit action for a search form or combobox. Some
		// sites update the URL before their results arrive; wait briefly for network
		// activity to settle, but never hold a caller beyond this bounded window.
		if w, ok := tab.(interface{ WaitIdle(context.Context) error }); ok {
			idleCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			_ = w.WaitIdle(idleCtx)
			cancel()
		}
	}
	return contracts.ActionResult{OK: true, Message: "pressed " + spec}, nil
}
