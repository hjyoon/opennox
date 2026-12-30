package opennox

import (
	"image"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestConsoleBackgroundPreservesOriginalPackedColor450E90(t *testing.T) {
	const (
		previousPixel = uint16(0x3df7)
		previousColor = uint32(0x13955942)
		dimmedPixel   = (previousPixel & 0xfbde) >> 1
	)
	r := NewNoxRender(noxrender.NewRender(nil, nil))
	t.Cleanup(r.Part.Free)
	r.SetData(&noxrender.RenderData{})
	frame := noximage.NewImage16(image.Rect(0, 0, 12, 8))
	r.SetPixBuffer(frame)
	windowArea := image.Rect(3, 2, 7, 4)
	windows := gui.New(r.NoxRender)
	t.Cleanup(windows.DestroyAll)
	win := windows.NewWindowRaw(nil, gui.StatusEnabled, windowArea.Min.X, windowArea.Min.Y, windowArea.Dx(), windowArea.Dy(), nil)

	for _, tc := range []struct {
		name        string
		background  uint32
		translucent bool
		pixels      [2]uint16
		wantColor   uint32
	}{
		{"transparent", noxcolor.Transparent32RGBA5551, false, [2]uint16{previousPixel, previousPixel}, previousColor},
		{"transparent when dimmed", noxcolor.Transparent32RGBA5551, true, [2]uint16{previousPixel, previousPixel}, previousColor},
		{"black", 0, false, [2]uint16{}, 0},
		{"distinct packed words", 0x5a6b1357, false, [2]uint16{0x1357, 0x5a6b}, 0x5a6b1357},
		{"nonzero transparent bits", 0x80010002, false, [2]uint16{0x0002, 0x8001}, 0x80010002},
		{"dimmed with nonzero transparent bits", 0x80010002, true, [2]uint16{dimmedPixel, dimmedPixel}, previousColor},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for i := range frame.Pix {
				frame.Pix[i] = previousPixel
			}
			r.Data().SetColor2Packed(previousColor)
			draw := &gui.WindowData{BgColorVal: tc.background}
			if got := drawConsoleWindowBackground_450E90(r, win, draw, tc.translucent); got != 1 {
				t.Fatalf("draw callback returned %d, want 1", got)
			}
			if got := r.Data().Color2Packed(); got != tc.wantColor {
				t.Errorf("primitive color = %08x, want %08x", got, tc.wantColor)
			}
			for y := frame.Rect.Min.Y; y < frame.Rect.Max.Y; y++ {
				for x, got := range frame.Row(y) {
					want := previousPixel
					if image.Pt(x, y).In(windowArea) {
						want = tc.pixels[(x-windowArea.Min.X)&1]
					}
					if got != want {
						t.Fatalf("pixel (%d, %d) = %04x, want %04x", x, y, got, want)
					}
				}
			}
		})
	}
}
