package browser

// Drag and drop with the browser's own mouse events: press, move, release.

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

func (t *CDPTab) DragAndDrop(ctx context.Context, from, to string) error {
	src, err := t.resolveRod(ctx, from)
	if err != nil {
		return fmt.Errorf("drag from %s: %w", from, err)
	}
	dst, err := t.resolveRod(ctx, to)
	if err != nil {
		return fmt.Errorf("drag to %s: %w", to, err)
	}
	if err := src.Context(ctx).ScrollIntoView(); err != nil {
		return fmt.Errorf("drag from %s: scroll into view: %w", from, err)
	}

	start, err := centreOf(src)
	if err != nil {
		return fmt.Errorf("drag from %s: %w", from, err)
	}
	end, err := centreOf(dst)
	if err != nil {
		return fmt.Errorf("drag to %s: %w", to, err)
	}

	// A target below the fold is a target the pointer cannot reach. Scroll until
	// the pair is on screen, then measure again — the scroll moved the source too.
	if w, h, ok := viewportSize(t); ok && (outside(end, w, h) || outside(start, w, h)) {
		dy := math.Min(start.Y, end.Y) - 80
		if err := t.Scroll(ctx, 0, dy); err != nil {
			return fmt.Errorf("drag: scroll the pair into view: %w", err)
		}
		if start, err = centreOf(src); err != nil {
			return fmt.Errorf("drag from %s: %w", from, err)
		}
		if end, err = centreOf(dst); err != nil {
			return fmt.Errorf("drag to %s: %w", to, err)
		}
	}

	page := t.Page.Context(ctx)
	if err := page.Mouse.MoveTo(start); err != nil {
		return fmt.Errorf("drag: move to source: %w", err)
	}
	if err := page.Mouse.Down(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("drag: press: %w", err)
	}
	if err := page.Mouse.MoveLinear(end, 12); err != nil {
		_ = page.Mouse.Up(proto.InputMouseButtonLeft, 1)
		return fmt.Errorf("drag: move to target: %w", err)
	}
	if err := page.Mouse.Up(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("drag: release: %w", err)
	}
	return nil
}

// centreOf is the element's centre in viewport coordinates.

func centreOf(el *rod.Element) (proto.Point, error) {
	res, err := el.Eval(`() => {
		const r = this.getBoundingClientRect();
		return ((r.left + r.width / 2) | 0) + "," + ((r.top + r.height / 2) | 0);
	}`)
	if err != nil {
		return proto.Point{}, err
	}
	parts := strings.Split(res.Value.Str(), ",")
	if len(parts) != 2 {
		return proto.Point{}, fmt.Errorf("unexpected element geometry %q", res.Value.Str())
	}
	x, errX := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	y, errY := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if errX != nil || errY != nil {
		return proto.Point{}, fmt.Errorf("unexpected element geometry %q", res.Value.Str())
	}
	return proto.Point{X: x, Y: y}, nil
}
