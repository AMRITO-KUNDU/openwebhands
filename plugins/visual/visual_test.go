package visual

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestPixelChangeRatio(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 10, 10))
	b := image.NewRGBA(image.Rect(0, 0, 10, 10))
	b.Set(0, 0, color.RGBA{R: 255, A: 255})
	encode := func(i image.Image) []byte {
		var out bytes.Buffer
		if err := png.Encode(&out, i); err != nil {
			t.Fatal(err)
		}
		return out.Bytes()
	}
	x, y := encode(a), encode(b)
	if ratio, err := (Plugin{}).Compare(x, x); err != nil || ratio != 0 {
		t.Fatalf("unchanged: %v %v", ratio, err)
	}
	if ratio, err := (Plugin{}).Compare(x, y); err != nil || ratio != 0.01 {
		t.Fatalf("changed: %v %v", ratio, err)
	}
	if _, err := (Plugin{}).Compare(x, []byte("invalid")); err == nil {
		t.Fatal("accepted invalid image")
	}
}
