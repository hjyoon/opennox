package noxrender

import (
	"image"
	"log/slog"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
)

func TestSplitTypedColorKeepsFiveBitArithmetic(t *testing.T) {
	for word := 0; word <= 0xffff; word++ {
		want := Color16{
			R: uint16((word>>10)&31) * 8,
			G: uint16((word>>5)&31) * 8,
			B: uint16(word&31) * 8,
		}
		if got := SplitColor(noxcolor.RGBA5551(word)); got != want {
			t.Fatalf("word=%04x: got %+v, want %+v", word, got, want)
		}
	}
}

func TestRGB5551AlphaLineKeepsFiveBitArithmetic(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  uint16
		want uint16
	}{
		{name: "white", src: 0x7fff, want: 0x7bde},
		{name: "red", src: 0x7c00, want: 0x7800},
		{name: "green", src: 0x03e0, want: 0x03c0},
		{name: "blue", src: 0x001f, want: 0x001e},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pix := noximage.NewImage16(image.Rect(0, 0, 3, 1))
			d := newRenderData(3, 1)
			d.SetAlpha(255)
			r := NewRender(slog.Default(), nil)
			r.SetData(d)
			r.SetPixBuffer(pix)
			for _, endX := range []int{0, 1, pix.Rect.Max.X} {
				clear(pix.Pix)
				r.DrawLineAlpha(image.Point{}, image.Pt(endX, 0), noxcolor.RGBA5551(tc.src))
				for x, got := range pix.Pix {
					var want uint16
					if x <= endX {
						want = tc.want
					}
					if got != want {
						t.Fatalf("line ending at x=%d: pixel %d = %04x, want %04x", endX, x, got, want)
					}
				}
			}
		})
	}
}
