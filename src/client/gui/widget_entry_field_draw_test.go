package gui

import (
	"image"
	"image/color"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
)

func TestEntryFieldDrawKeepsCaptionOutsideBox(t *testing.T) {
	r := listBoxTestRender(t)
	g := New(r)
	t.Cleanup(g.DestroyAll)
	for _, tc := range []struct {
		label    string
		password uint32
		focus    bool
	}{
		{label: "Login Name"},
		{label: "Password", password: 1, focus: true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			pix := noximage.NewImage16(r.Data().Rect3())
			r.SetPixBuffer(pix)
			draw := WindowData{Style: StyleEntryField}
			draw.SetText(tc.label)
			draw.SetFont(r.Fonts.FontPtrByName("default"))
			draw.SetTextColor(color.White)
			draw.SetEnabledColor(noxcolor.RGB5551Color(0, 120, 0))
			draw.SetHighlightColor(noxcolor.RGB5551Color(0, 200, 0))
			draw.SetBackgroundColor(noxcolor.RGB5551Color(0, 0, 64))
			opts := EntryFieldData{Field_1040: 10, Field_1042: 130, Field_1024: tc.password}
			win := NewEntryFieldRaw(g, nil, StatusEnabled|StatusOneLine, 40, 20, 200, 20, &draw, &opts)
			if win == nil {
				t.Fatal("cannot create entry field")
			}
			defer func() { win.Destroy(); g.FreeDestroyed() }()
			SetEntryFieldValue(win, "test")
			border := draw.EnabledColor()
			if tc.focus {
				win.Focus()
				border = draw.HighlightColor()
			}
			win.Draw()
			borderPixel := uint16(noxcolor.ToRGBA5551Color(border))
			backgroundPixel := uint16(noxcolor.ToRGBA5551Color(draw.BackgroundColor()))

			box := image.Rect(110, 20, 240, 40)
			interior := box.Inset(1)
			var label, value bool
			for y := 20; y < 40; y++ {
				for x := 40; x < 240; x++ {
					pt := image.Pt(x, y)
					got := pix.Pix[pix.PixOffset(x, y)]
					switch {
					case !pt.In(box):
						if got == borderPixel || got == backgroundPixel {
							t.Fatalf("edit box pixel outside %v at %v", box, pt)
						}
						label = label || got != 0
					case !pt.In(interior):
						if got != borderPixel {
							t.Fatalf("border pixel at %v = %#04x, want %#04x", pt, got, borderPixel)
						}
					default:
						value = value || got != backgroundPixel
					}
				}
			}
			if !label || !value {
				t.Fatalf("missing caption or entry glyphs (caption=%t, entry=%t)", label, value)
			}
			if got := pix.Pix[pix.PixOffset(235, 30)]; got != backgroundPixel {
				t.Fatalf("edit box background = %#04x, want %#04x", got, backgroundPixel)
			}
		})
	}
}
