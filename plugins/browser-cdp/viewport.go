package browser

// The viewport: its size, and whether a point falls outside it.

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-rod/rod/lib/proto"
)

func (t *CDPTab) SetViewportSize(ctx context.Context, width, height int) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("viewport needs a positive width and height")
	}
	if _, err := t.CallCDP(ctx, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width":             width,
		"height":            height,
		"deviceScaleFactor": 1,
		"mobile":            false,
	}); err != nil {
		return fmt.Errorf("set viewport: %w", err)
	}
	return nil
}

// AddInitScript runs source in every document before the page's own scripts.

func viewportSize(t *CDPTab) (float64, float64, bool) {
	out, err := t.Eval(context.Background(), `(() => innerWidth + "," + innerHeight)()`)
	if err != nil {
		return 0, 0, false
	}
	parts := strings.Split(out, ",")
	if len(parts) != 2 {
		return 0, 0, false
	}
	w, errW := strconv.ParseFloat(parts[0], 64)
	h, errH := strconv.ParseFloat(parts[1], 64)
	if errW != nil || errH != nil {
		return 0, 0, false
	}
	return w, h, true
}

func outside(p proto.Point, w, h float64) bool {
	return p.X < 0 || p.Y < 0 || p.X > w || p.Y > h
}

// DocumentResponse is the main-document response of the last navigation.
