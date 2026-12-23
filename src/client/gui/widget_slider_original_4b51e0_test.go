package gui

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"os"
	"testing"

	"github.com/opennox/libs/noximage"
)

func TestColorSliderTrackOriginal4B51E0(t *testing.T) {
	// GAME.EXE draws both track variants into an RGB555 frame. Only the
	// Win32 SetRect import is supplied by the capture harness.
	var fixture struct {
		GameExeSHA256 string
		Width, Height int
		PreviousColor uint32
		Cases         []struct {
			Name, FrameSHA256        string
			Vertical, Focus, Enabled bool
			AlphaEnabled             bool
			Alpha                    byte
			Pos, Size                [2]int
			Parent                   *[2]int
			Clip                     *[4]int
			Stride                   int
			Background, Line         uint32
			Highlight, DisabledColor uint32
			Selected, ColorAfter     uint32
		}
	}
	raw, err := os.ReadFile("testdata/color_slider_draw_original_4b51e0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const originalSHA256 = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != originalSHA256 || len(fixture.Cases) == 0 {
		t.Fatal("missing color slider vectors for GAME.EXE")
	}

	r := listBoxTestRender(t)
	g := New(r)
	t.Cleanup(g.DestroyAll)
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			status, style := StatusFlags(0), StyleHorizSlider
			if tc.Enabled {
				status = StatusEnabled
			}
			if tc.Vertical {
				style = StyleVertSlider
			}
			draw := WindowData{
				Style: style, BgColorVal: tc.Background, EnColorVal: tc.Line, HlColorVal: tc.Highlight,
				DisColorVal: tc.DisabledColor, SelColorVal: tc.Selected,
			}
			if tc.Focus {
				draw.StateFlags = 2
			}
			var parent *Window
			if tc.Parent != nil {
				parent = g.NewWindowRaw(nil, StatusEnabled, tc.Parent[0], tc.Parent[1], fixture.Width, fixture.Height, nil)
			}
			win := NewSliderRaw(g, parent, status, tc.Pos[0], tc.Pos[1], tc.Size[0], tc.Size[1], &draw, &SliderData{Max: 3})
			if win == nil {
				t.Fatal("slider creation failed")
			}

			bounds := image.Rect(0, 0, fixture.Width, fixture.Height)
			frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*fixture.Height), Stride: tc.Stride, Rect: bounds}
			raster := make([]byte, len(frame.Pix)*2)
			for i := range frame.Pix {
				frame.Pix[i] = uint16((i*41 + 0x81f) & 0x7fff)
			}
			r.SetPixBuffer(frame)
			data := r.Data()
			data.SetClip(tc.Clip != nil)
			if c := tc.Clip; c != nil {
				data.SetImageClipBounds(image.Rect(c[0], c[1], c[2], c[3]))
				data.SetPrimitiveClipBounds(image.Rect(c[0], c[1], c[2]-1, c[3]-1))
			}
			data.SetAlphaEnabled(tc.AlphaEnabled)
			data.SetAlpha(tc.Alpha)
			data.SetColor2Packed(fixture.PreviousColor)

			win.Draw()
			for i, pixel := range frame.Pix {
				binary.LittleEndian.PutUint16(raster[2*i:], pixel)
			}
			sum := sha256.Sum256(raster)
			if hex.EncodeToString(sum[:]) != tc.FrameSHA256 || data.Color2Packed() != tc.ColorAfter {
				t.Errorf("frame=%x, last color=%08x; original frame=%s, color=%08x", sum, data.Color2Packed(), tc.FrameSHA256, tc.ColorAfter)
			}
			if data.IsAlphaEnabled() != tc.AlphaEnabled || data.Alpha() != tc.Alpha {
				t.Errorf("track changed alpha state: enabled=%t alpha=%d", data.IsAlphaEnabled(), data.Alpha())
			}
		})
	}
}
