// Package visual supplies browser-native capture and image comparison. It is a
// replaceable engine plugin, not a transport-specific screenshot implementation.
package visual

import (
	"bytes"
	"context"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"image"
	_ "image/png"
)

type Plugin struct{}

func (Plugin) Capture(ctx context.Context, tab contracts.Tab, full bool) ([]byte, error) {
	return tab.Screenshot(ctx, full)
}

// pixelChangeRatio compares two decoded images, refusing excessive dimensions
// before allocating. PNG compression differences alone do not count as pixels.
func (Plugin) Compare(a, b []byte) (float64, error) {
	if bytes.Equal(a, b) {
		return 0, nil
	}
	read := func(data []byte) (image.Image, error) {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		if cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > 25_000_000 {
			return nil, fmt.Errorf("image exceeds 25 million pixels")
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		return img, err
	}
	x, e := read(a)
	if e != nil {
		return 0, e
	}
	y, e := read(b)
	if e != nil {
		return 0, e
	}
	if x.Bounds() != y.Bounds() {
		return 1, nil
	}
	bounds := x.Bounds()
	changed := 0
	for j := bounds.Min.Y; j < bounds.Max.Y; j++ {
		for i := bounds.Min.X; i < bounds.Max.X; i++ {
			r, g, b, a := x.At(i, j).RGBA()
			rr, gg, bb, aa := y.At(i, j).RGBA()
			if r != rr || g != gg || b != bb || a != aa {
				changed++
			}
		}
	}
	return float64(changed) / float64(bounds.Dx()*bounds.Dy()), nil
}
