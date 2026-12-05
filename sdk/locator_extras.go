package stagehand

import (
	"context"
	"encoding/json"
	"fmt"

	"openwebhands/contracts"
)

// Point is a position in the viewport, in CSS pixels.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// LocatorSetInputFilesOptions configures a file upload.
type LocatorSetInputFilesOptions struct {
	Force   *bool    `json:"force,omitempty"`
	Timeout *float64 `json:"timeout,omitempty"`
}

// InnerHTML is the element's inner markup.
func (l *PageLocator) InnerHTML(ctx context.Context) (string, error) {
	return l.evalString(ctx, "innerHTML", "inner HTML")
}

// TextContent is the element's text, including what is not visible.
func (l *PageLocator) TextContent(ctx context.Context) (string, error) {
	return l.evalString(ctx, "textContent", "text content")
}

// IsChecked reports whether a checkbox or radio is set.
func (l *PageLocator) IsChecked(ctx context.Context) (bool, error) {
	var checked bool
	err := l.page.tab.Act(ctx, l.selector, func(el contracts.Actable) error {
		v, err := el.Checked(ctx)
		checked = v
		return err
	})
	if err != nil {
		return false, fmt.Errorf("is checked %s: %w", l.selector, err)
	}
	return checked, nil
}

// SetInputFiles points a file input at paths on this machine.
func (l *PageLocator) SetInputFiles(ctx context.Context, paths []string, options *LocatorSetInputFilesOptions) error {
	if len(paths) == 0 {
		return fmt.Errorf("set input files %s: at least one path is required", l.selector)
	}
	if err := l.page.tab.Act(ctx, l.selector, func(el contracts.Actable) error {
		return el.SetFiles(ctx, paths)
	}); err != nil {
		return fmt.Errorf("set input files %s: %w", l.selector, err)
	}
	return nil
}

// ScrollTo brings the element into view, centred where the page allows it.
func (l *PageLocator) ScrollTo(ctx context.Context, options *LocatorWaitForOptions) error {
	sel, err := l.resolved(ctx)
	if err != nil {
		return err
	}
	js := fmt.Sprintf(`(() => {
		const el = %s;
		if (!el) return "missing";
		el.scrollIntoView({ block: "center", inline: "center" });
		return "ok";
	})()`, elementJS(sel))
	out, err := l.page.tab.Eval(ctx, js)
	if err != nil {
		return fmt.Errorf("scroll to %s: %w", l.selector, err)
	}
	if out != "ok" {
		return fmt.Errorf("scroll to %s: element not found", l.selector)
	}
	return nil
}

// Highlight draws a visible outline around the element, so a person watching the
// screen can see what the agent is about to act on.
func (l *PageLocator) Highlight(ctx context.Context) error {
	sel, err := l.resolved(ctx)
	if err != nil {
		return err
	}
	js := fmt.Sprintf(`(() => {
		const el = %s;
		if (!el) return "missing";
		el.scrollIntoView({ block: "center", inline: "center" });
		el.style.outline = "3px solid #ff2d55";
		el.style.outlineOffset = "2px";
		return "ok";
	})()`, elementJS(sel))
	out, err := l.page.tab.Eval(ctx, js)
	if err != nil {
		return fmt.Errorf("highlight %s: %w", l.selector, err)
	}
	if out != "ok" {
		return fmt.Errorf("highlight %s: element not found", l.selector)
	}
	return nil
}

// Centroid is the element's centre, in viewport coordinates.
func (l *PageLocator) Centroid(ctx context.Context) (Point, error) {
	// JSON.stringify because the driver hands back the value as text: an object
	// arrives as Go's own formatting, which is not JSON and cannot be decoded.
	sel, err := l.resolved(ctx)
	if err != nil {
		return Point{}, err
	}
	js := fmt.Sprintf(`(() => {
		const el = %s;
		if (!el) return null;
		const r = el.getBoundingClientRect();
		return JSON.stringify({ x: r.left + r.width / 2, y: r.top + r.height / 2 });
	})()`, elementJS(sel))
	raw, err := l.page.tab.Eval(ctx, js)
	if err != nil {
		return Point{}, fmt.Errorf("centroid of %s: %w", l.selector, err)
	}
	if raw == "" || raw == "null" {
		return Point{}, fmt.Errorf("centroid of %s: element not found", l.selector)
	}
	var p Point
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return Point{}, fmt.Errorf("centroid of %s: %w", l.selector, err)
	}
	return p, nil
}

// evalString reads one string property off the element.
func (l *PageLocator) evalString(ctx context.Context, property, label string) (string, error) {
	sel, err := l.resolved(ctx)
	if err != nil {
		return "", err
	}
	js := fmt.Sprintf(`(() => {
		const el = %s;
		if (!el) return "";
		const v = el[%q];
		return typeof v === "string" ? v : "";
	})()`, elementJS(sel), property)
	out, err := l.page.tab.Eval(ctx, js)
	if err != nil {
		return "", fmt.Errorf("%s of %s: %w", label, l.selector, err)
	}
	return out, nil
}
