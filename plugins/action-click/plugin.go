package click

import (
	"context"
	"fmt"

	"openwebhands/contracts"
)

// ClickAction implements contracts.ActionDispatcher.Click using go-rod.
type ClickAction struct {
	HandleMap map[string]string // handle -> XPath / "ax:role|name" / PinchTab ref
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
		return contracts.ActionResult{OK: true, Message: "clicked — followed a new tab to " + url}, nil
	}
	return contracts.ActionResult{OK: true, Message: "clicked"}, nil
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
	if err := tab.Keys(ctx, spec); err != nil {
		return contracts.ActionResult{OK: false, Message: err.Error()}, nil
	}
	return contracts.ActionResult{OK: true, Message: "pressed " + spec}, nil
}
