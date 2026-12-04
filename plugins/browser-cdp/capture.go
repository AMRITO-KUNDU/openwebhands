package browser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strconv"
	"strings"

	"github.com/go-rod/rod/lib/proto"
	"openwebhands/contracts"
)

// Screenshots, and the labelled overlay See draws over them.
//
// The overlay is what makes a picture usable by a text-first agent: the boxes
// carry the same handles the text outline uses, so a vision model and the outline
// are talking about the same element.

func textWidth(s string, scale int) int {
	if s == "" {
		return 0
	}
	return (len([]rune(s))*4 - 1) * scale
}

func drawText(dst *image.RGBA, x, y int, s string, scale int, c color.RGBA) {
	cx := x
	for _, r := range s {
		g, ok := digitGlyphs[r]
		if !ok {
			cx += 4 * scale
			continue
		}
		for row := 0; row < 5; row++ {
			for col := 0; col < 3; col++ {
				if g[row]&(1<<uint(2-col)) == 0 {
					continue
				}
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						px, py := cx+col*scale+dx, y+row*scale+dy
						if image.Pt(px, py).In(dst.Bounds()) {
							dst.SetRGBA(px, py, c)
						}
					}
				}
			}
		}
		cx += 4 * scale
	}
}

func fillRect(dst *image.RGBA, x, y, w, h int, c color.RGBA) {
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			if image.Pt(px, py).In(dst.Bounds()) {
				dst.SetRGBA(px, py, c)
			}
		}
	}
}

func strokeRect(dst *image.RGBA, x, y, w, h, t int, c color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	fillRect(dst, x, y, w, t, c)
	fillRect(dst, x, y+h-t, w, t, c)
	fillRect(dst, x, y, t, h, c)
	fillRect(dst, x+w-t, y, t, h, c)
}

// See captures the page with each named element outlined and labelled.
func (t *CDPTab) See(ctx context.Context, marks []contracts.Grounding, fullPage bool) ([]byte, error) {
	type placed struct {
		x, y, w, h int
		label      string
	}
	var found []placed

	// The screenshot is in device pixels; getBoundingClientRect is in CSS pixels.
	dpr := 1.0
	if v, err := t.Eval(ctx, "window.devicePixelRatio || 1"); err == nil {
		if f, e := strconv.ParseFloat(strings.TrimSpace(v), 64); e == nil && f > 0 {
			dpr = f
		}
	}

	for _, m := range marks {
		el, err := t.resolveRod(ctx, m.Identifier)
		if err != nil {
			continue // a mark that cannot be placed is simply not drawn
		}
		res, err := el.Eval(`() => {
			const r = this.getBoundingClientRect();
			return [r.left, r.top, r.width, r.height].join(',');
		}`)
		if err != nil || res == nil {
			continue
		}
		parts := strings.Split(res.Value.Str(), ",")
		if len(parts) != 4 {
			continue
		}
		var f [4]float64
		bad := false
		for i := range parts {
			v, e := strconv.ParseFloat(parts[i], 64)
			if e != nil {
				bad = true
				break
			}
			f[i] = v
		}
		if bad {
			continue
		}
		found = append(found, placed{
			x:     int(f[0] * dpr),
			y:     int(f[1] * dpr),
			w:     int(f[2] * dpr),
			h:     int(f[3] * dpr),
			label: m.Label,
		})
	}

	raw, err := t.Screenshot(ctx, fullPage)
	if err != nil {
		return nil, err
	}
	src, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), src, image.Point{}, draw.Src)

	box := color.RGBA{0xE5, 0x39, 0x35, 0xFF}
	tag := color.RGBA{0x0B, 0x0B, 0x0B, 0xFF}
	txt := color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	const scale = 2
	const minBox = 6 // a stroke on a smaller box than this is just noise
	// Only boxes with room for a readable label get one. A dense navigation has
	// hundreds of small links; labelling each produces a wall of overlapping
	// numbers that hides the page and grounds nothing. Small boxes keep their
	// outline — the layout is still visible — and the text legend still names them.
	const minLabel = 18

	var taken []image.Rectangle
	free := func(r image.Rectangle) bool {
		for _, t := range taken {
			if r.Overlaps(t) {
				return false
			}
		}
		return true
	}

	for _, p := range found {
		if p.w < minBox || p.h < minBox {
			continue
		}
		strokeRect(dst, p.x, p.y, p.w, p.h, 2, box)

		if p.w < minLabel || p.h < minLabel {
			continue
		}

		lw := textWidth(p.label, scale) + 6
		lh := 5*scale + 6

		// Try above the box, then inside its top-left, then below. A label that
		// lands on another label makes both unreadable, which is worse than no
		// label at all — and on a page with a hundred and fifty of them that is
		// exactly what happened. A box that can carry no label keeps its outline,
		// and the text legend still names it.
		for _, c := range []image.Point{
			{p.x, p.y - lh},
			{p.x + 2, p.y + 2},
			{p.x, p.y + p.h},
		} {
			r := image.Rect(c.X, c.Y, c.X+lw, c.Y+lh)
			if r.Min.X < 0 || r.Min.Y < 0 || !r.In(dst.Bounds()) || !free(r) {
				continue
			}
			fillRect(dst, c.X, c.Y, lw, lh, tag)
			drawText(dst, c.X+3, c.Y+3, p.label, scale, txt)
			taken = append(taken, r)
			break
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (t *CDPTab) Screenshot(ctx context.Context, fullPage bool) ([]byte, error) {
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	return t.Page.Context(ctx).Screenshot(fullPage, nil)
}

// PDF renders the page to PDF bytes.
// Emulate overrides device metrics, locale, geolocation, colour scheme and
// network state over CDP. Zero values leave that override untouched.
// jsonLiteral renders a Go string as a JSON string literal, so it can be embedded
// in a script without a quote or a newline in it breaking out.
func jsonLiteral(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `""`
	}
	return string(b)
}

// CropPNG captures one rectangle of the page, in CSS pixels.
//
// It is how a code gets out of the browser and into a person's hands. A login QR
// is drawn for a phone's camera to read; nothing else can read it — not the
// agent, not the accessibility tree, not the DOM, which holds only pixels. So
// the honest move is to hand the picture over rather than pretend to decode it.
func (t *CDPTab) CropPNG(ctx context.Context, x, y, w, h float64) ([]byte, error) {
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	if w < 8 || h < 8 {
		return nil, fmt.Errorf("nothing to capture: the box is %.0fx%.0f", w, h)
	}
	res, err := proto.PageCaptureScreenshot{
		Format: proto.PageCaptureScreenshotFormatPng,
		Clip:   &proto.PageViewport{X: x, Y: y, Width: w, Height: h, Scale: 1},
	}.Call(t.Page)
	if err != nil {
		return nil, err
	}
	return res.Data, nil
}
