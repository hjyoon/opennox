package noxrender

import (
	"image"
	"image/png"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
	"github.com/stretchr/testify/require"
)

func TestDrawPixelIncludesTheLastPrimitiveColumnAndRow(t *testing.T) {
	pix := noximage.NewImage16(image.Rect(4, 3, 12, 9))
	data := newRenderData(8, 6)
	data.SetClip(true)
	data.SetPrimitiveClipBounds(image.Rect(6, 5, 9, 7))
	render := NewRender(slog.Default(), nil)
	render.SetData(data)
	render.SetPixBuffer(pix)

	const color = noxcolor.RGBA5551(0x35A6)
	for y := pix.Rect.Min.Y; y < pix.Rect.Max.Y; y++ {
		for x := pix.Rect.Min.X; x < pix.Rect.Max.X; x++ {
			render.DrawPixel(image.Pt(x, y), color)
		}
	}
	for y := pix.Rect.Min.Y; y < pix.Rect.Max.Y; y++ {
		for x := pix.Rect.Min.X; x < pix.Rect.Max.X; x++ {
			want := noxcolor.RGBA5551(0)
			if x >= 6 && x <= 9 && y >= 5 && y <= 7 {
				want = color
			}
			if got := pix.RGBA5551At(x, y); got != want {
				t.Errorf("pixel (%d,%d) = %#04x, want %#04x", x, y, uint16(got), uint16(want))
			}
		}
	}
}

func TestDrawCircle(t *testing.T) {
	sz := image.Pt(100, 100)
	d := newRenderData(sz.X, sz.Y)
	img := noximage.NewImage16(image.Rectangle{Max: sz})
	r := NewRender(slog.Default(), nil)
	r.SetPixBuffer(img)
	r.SetData(d)

	cl := noxcolor.RGB5551Color(200, 50, 25)
	for i := 0; i < 5; i++ {
		r.DrawCircleOpaque(70, 70, 10+10*i, cl)
	}
	cl2 := noxcolor.RGB5551Color(0, 255, 25)
	for i := 0; i < 5; i++ {
		r.DrawCircleAlpha(21, 20, 10+10*i, cl2)
	}
	cl3 := noxcolor.RGB5551Color(0, 0, 255)
	cl4 := noxcolor.RGB5551Color(255, 255, 0)
	d.SetClip(true)
	d.SetImageClipBounds(image.Rect(20, 20, 70, 70))
	for i := 0; i < 5; i++ {
		r.DrawCircleOpaque(70, 20, 10+10*i, cl3)
		r.DrawCircleAlpha(20, 70, 10+10*i, cl4)
	}

	f, err := os.Create(filepath.Join(t.TempDir(), "circles.png"))
	require.NoError(t, err)
	defer f.Close()
	err = png.Encode(f, img)
	require.NoError(t, err)
}

func TestAlphaCircleOriginalCardinalPixels(t *testing.T) {
	const (
		size            = 16
		red             = noxcolor.RGBA5551(0x7c00)
		quarterRed      = uint16(0x1c00)
		twiceBlendedRed = uint16(0x3400)
	)
	for _, tc := range []struct {
		name string
		clip image.Rectangle
		left uint16
	}{
		{name: "contained", clip: image.Rect(0, 0, size, size), left: twiceBlendedRed},
		{name: "clipped", clip: image.Rect(4, 3, size, size)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame := noximage.NewImage16(image.Rect(0, 0, size, size))
			data := newRenderData(size, size)
			data.SetClip(true)
			data.SetImageClipBounds(tc.clip)
			data.SetAlphaEnabled(true)
			data.SetAlpha(128)
			render := NewRender(nil, nil)
			t.Cleanup(render.Part.Free)
			render.SetData(data)
			render.SetPixBuffer(frame)
			render.DrawCircle(6, 6, 4, red)

			require.Equal(t, twiceBlendedRed, frame.Pix[frame.PixOffset(10, 6)])
			require.Equal(t, twiceBlendedRed, frame.Pix[frame.PixOffset(6, 10)])
			require.Equal(t, quarterRed, frame.Pix[frame.PixOffset(10, 7)])
			require.Equal(t, tc.left, frame.Pix[frame.PixOffset(2, 6)])
		})
	}
}

func TestDrawLines(t *testing.T) {
	sz := image.Pt(100, 100)
	d := newRenderData(sz.X, sz.Y)
	img := noximage.NewImage16(image.Rectangle{Max: sz})
	r := NewRender(slog.Default(), nil)
	r.SetPixBuffer(img)
	r.SetData(d)
	c := sz.Div(2)

	cl := noxcolor.RGB5551Color(200, 50, 25)
	for a := 0; a < 360; a += 15 {
		dx := int(30 * math.Cos(math.Pi*float64(a)/180))
		dy := int(30 * math.Sin(math.Pi*float64(a)/180))
		r.DrawLine(c, c.Add(image.Pt(dx, dy)), cl)
	}
	cl2 := noxcolor.RGB5551Color(0, 255, 25)
	c = c.Add(image.Pt(10, -10))
	d.SetAlpha(0x80)
	d.SetAlphaEnabled(true)
	for a := 0; a < 360; a += 15 {
		dx := int(15 * math.Cos(math.Pi*float64(a)/180))
		dy := int(15 * math.Sin(math.Pi*float64(a)/180))
		r.DrawLine(c, c.Add(image.Pt(dx, dy)), cl2)
	}

	f, err := os.Create(filepath.Join(t.TempDir(), "lines.png"))
	require.NoError(t, err)
	defer f.Close()
	err = png.Encode(f, img)
	require.NoError(t, err)
}

func TestOpaqueSpansClipToTheVisibleImage(t *testing.T) {
	for _, tc := range []struct {
		name  string
		color noxcolor.RGBA5551
		draw  func(*NoxRender)
		want  image.Rectangle
	}{
		{
			name: "reversed black line with inclusive clip edge",
			draw: func(r *NoxRender) { r.DrawLineHorizontal(20, 7, -5, noxcolor.RGBA5551(0)) },
			want: image.Rect(6, 7, 10, 8),
		},
		{
			name:  "colored rectangle with exclusive clip edge",
			color: 0xfc02,
			draw:  func(r *NoxRender) { r.DrawRectFilledOpaque(4, 3, 20, 20, noxcolor.RGBA5551(0xfc02)) },
			want:  image.Rect(6, 5, 9, 7),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pix := noximage.NewImage16(image.Rect(4, 3, 12, 9))
			const untouched = 0x0123
			for i := range pix.Pix {
				pix.Pix[i] = untouched
			}
			d := newRenderData(8, 6)
			d.SetClip(true)
			d.SetImageClipBounds(image.Rect(5, 5, 9, 7))
			d.SetPrimitiveClipBounds(image.Rect(5, 5, 9, 7))
			r := NewRender(slog.Default(), nil)
			r.SetData(d)
			r.SetPixBuffer(pix.SubImage(image.Rect(6, 4, 10, 8)))
			tc.draw(r)
			for y := pix.Rect.Min.Y; y < pix.Rect.Max.Y; y++ {
				for x := pix.Rect.Min.X; x < pix.Rect.Max.X; x++ {
					want := noxcolor.RGBA5551(untouched)
					if image.Pt(x, y).In(tc.want) {
						want = tc.color
					}
					if got := pix.RGBA5551At(x, y); got != want {
						t.Fatalf("pixel (%d,%d) = %04x, want %04x", x, y, uint16(got), uint16(want))
					}
				}
			}
		})
	}
}

func TestHalfRectangleMatchesGAMEEXE_RGB555MMX_49D540(t *testing.T) {
	const width = 10
	pix := noximage.NewImage16(image.Rect(0, 0, width, 3))
	input := []uint16{0x0000, 0x0001, 0x0002, 0x001f, 0x03e0, 0x0c1f, 0x7c00, 0x7fff, 0x8000, 0xffff}
	want := []uint16{0x09ca, 0x09cb, 0x09cb, 0x19da, 0x0baa, 0x1dda, 0x45ca, 0x57ba, 0x09ca, 0x57ba}
	for y := 0; y < 3; y++ {
		copy(pix.Row(y), input)
	}
	data := newRenderData(width, 3)
	data.SetClip(false)
	data.SetAlphaEnabled(true)
	data.SetAlpha(96)
	render := NewRender(slog.Default(), nil)
	t.Cleanup(render.Part.Free)
	render.SetData(data)
	render.SetPixBuffer(pix)
	render.DrawRectFilledOpaque(-1, 1, width+1, 1, noxcolor.RGBA5551(0x1395))

	require.Equal(t, input, pix.Row(0))
	require.Equal(t, want, pix.Row(1))
	require.Equal(t, input, pix.Row(2))
}
