package click

import (
	"context"

	"github.com/go-rod/rod"
	browser "agentbrowser/plugins/browser-lightpanda"
	"agentbrowser/contracts"
)

// ClickAction implements contracts.ActionDispatcher.Click using go-rod.
type ClickAction struct {
	HandleMap map[string]string // handle -> XPath / "ax:role|name" / PinchTab ref
}

// Click clicks an element identified by handle.
func (a *ClickAction) Click(ctx context.Context, tab contracts.Tab, handle string) (contracts.ActionResult, error) {
	lt, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return contracts.ActionResult{OK: false, Message: "tab is not a LightpandaTab"}, nil
	}
	identifier, ok := a.HandleMap[handle]
	if !ok {
		return contracts.ActionResult{OK: false, Message: "handle not found"}, nil
	}

	if err := lt.Ensure(ctx); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, err
	}
	// Remember what was open, so a page this click produces can be noticed.
	before := lt.PageIDs(ctx)

	err := lt.Act(ctx, identifier, func(el *rod.Element) error {
		if err := el.ScrollIntoView(); err != nil {
			return err
		}
		// Act has already waited for the element to receive the pointer, so an
		// element that is still covered never reaches here. ClickAt prefers the
		// centre and falls back to an interior point, so a link whose centre sits
		// under a sibling image still works — which is what a person does.
		return lt.ClickAt(ctx, el)
	})
	if err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	// A click that opened a window leaves the caller on the old page otherwise —
	// the new one exists, but nothing points at it.
	if url, ok := lt.FollowNewPage(ctx, before); ok {
		return contracts.ActionResult{OK: true, Message: "clicked — followed a new tab to " + url}, nil
	}
	return contracts.ActionResult{OK: true, Message: "clicked"}, nil
}
