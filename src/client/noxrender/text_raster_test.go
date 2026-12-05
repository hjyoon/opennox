package noxrender

import (
	"image"
	"image/color"
	"image/draw"
	"log/slog"
	"slices"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/noximage"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

func TestTextRasterMatchesGenericDrawOver(t *testing.T) {
	clip := image.Rect(2, 2, 12, 10)
	bounds := image.Rect(-1, -1, 15, 13)
	maskBounds := image.Rect(0, 0, 8, 3)
	bitmap := &noxfont.Bitmap{Rect: maskBounds, Pix: []byte{0xf4, 0x29, 0x54}, Stride: 1}
	alphaMask := image.NewAlpha(maskBounds)
	for i := range alphaMask.Pix {
		alphaMask.Pix[i] = byte(i * 37)
	}
	for _, masks := range [][2]image.Image{{bitmap, &bitmapGlyphMask{bitmap}}, {alphaMask, alphaMask}} {
		for _, src := range []color.Color{
			noxcolor.RGB5551Color(255, 126, 31),
			color.NRGBA{R: 95, G: 222, B: 128, A: 160},
			noxcolor.TransparentRGBA5551,
		} {
			got, want := noximage.NewImage16(bounds), noximage.NewImage16(bounds)
			for i := range want.Pix {
				want.Pix[i] = uint16(2253 * (i + 55))
			}
			copy(got.Pix, want.Pix)
			target := &textDrawTarget{*got.SubImage(clip)}
			paint := image.Rect(0, 1, 8, 4)
			fill := image.NewUniform(src)
			draw.DrawMask(want.SubImage(clip), paint, fill, image.Point{}, masks[0], image.Point{}, draw.Over)
			draw.DrawMask(target, paint, fill, image.Point{}, masks[1], image.Point{}, draw.Over)
			if !slices.Equal(got.Pix, want.Pix) {
				t.Fatalf("typed %T mask over RGB5551 changed pixels with source %v", masks[1], src)
			}
			if allocs := testing.AllocsPerRun(10, func() {
				draw.DrawMask(target, paint, fill, image.Point{}, masks[1], image.Point{}, draw.Over)
			}); allocs != 0 {
				t.Fatalf("typed %T mask made %v heap allocations per glyph", masks[1], allocs)
			}
		}
	}
}

func TestDrawStringUsesCurrentCanvasAndColor(t *testing.T) {
	bitmap := &noxfont.Bitmap{Rect: image.Rect(0, 0, 8, 2), Stride: 1, Pix: []byte{0x87, 0x32}}
	face := &noxfont.Font{Ranges: []noxfont.Range{{StartChar: 'A', EndChar: 'A', Glyphs: []*noxfont.Bitmap{bitmap}}}}
	r := NewRender(slog.Default(), nil)
	data := newRenderData(18, 8)
	r.SetData(data)
	for i, clip := range []image.Rectangle{image.Rect(0, 0, 18, 8), image.Rect(4, 2, 16, 5)} {
		pix, want := noximage.NewImage16(image.Rect(0, 0, 18, 8)), noximage.NewImage16(image.Rect(0, 0, 18, 8))
		r.SetPixBuffer(pix)
		data.SetImageClipBounds(clip)
		fill := noxcolor.RGB5551Color(byte(255*i), 75, byte(255*(1-i)))
		data.SetTextColor(fill)
		pos := image.Pt(1, 3)
		ref := font.Drawer{
			Face: face, Dst: want.SubImage(clip), Src: image.NewUniform(fill),
			Dot: fixed.P(pos.X, pos.Y+face.Metrics().CapHeight.Round()),
		}
		ref.DrawString("AA")
		if end := r.DrawString(face, "AA", pos); end != ref.Dot.X.Round() || !slices.Equal(pix.Pix, want.Pix) {
			t.Fatalf("draw %d differs from the generic renderer", i)
		}
	}
}

func TestDrawStringUsesOriginalTabStops(t *testing.T) {
	bitmap := &noxfont.Bitmap{Rect: image.Rect(0, 0, 8, 2), Stride: 1, Pix: []byte{0x87, 0x32}}
	face := &noxfont.Font{Ranges: []noxfont.Range{{StartChar: 'A', EndChar: 'A', Glyphs: []*noxfont.Bitmap{bitmap}}}}
	r := NewRender(slog.Default(), nil)
	bounds := image.Rect(0, 0, 420, 12)
	data := newRenderData(bounds.Dx(), bounds.Dy())
	r.SetData(data)
	data.SetImageClipBounds(bounds)
	fill := noxcolor.RGB5551Color(255, 255, 255)
	data.SetTextColor(fill)
	pos := image.Pt(11, 3)

	for _, tabWidth := range []int{64, 100} {
		pix, want := noximage.NewImage16(bounds), noximage.NewImage16(bounds)
		r.SetPixBuffer(pix)
		r.SetTabWidth(tabWidth)
		ref := font.Drawer{Face: face, Dst: want, Src: image.NewUniform(fill)}
		for _, column := range []int{1, 3} {
			ref.Dot = fixed.P(pos.X+column*tabWidth, pos.Y+face.Metrics().CapHeight.Round())
			ref.DrawString("A")
		}
		if got := r.DrawString(face, "\tA\t\tA\t", pos); got != pos.X+4*tabWidth {
			t.Fatalf("tab width %d ended at X=%d, want %d", tabWidth, got, pos.X+4*tabWidth)
		}
		if !slices.Equal(pix.Pix, want.Pix) {
			t.Fatalf("tab width %d changed glyphs or line-relative positions", tabWidth)
		}
	}
}
