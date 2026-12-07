package gui

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/opennox/libs/client/seat"
	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
)

func TestEntryFieldDrawShowsIMEComposition(t *testing.T) {
	r := listBoxTestRender(t)
	for _, tc := range []struct {
		name     string
		password uint32
	}{
		{name: "chat"},
		{name: "password", password: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newEntryTextFixture(t, 6, EntryFieldData{TextCapacity: 16, MaskText: tc.password})
			f.g.r = r
			f.win.DrawData().SetTextColor(color.White)
			f.win.DrawData().SetFont(r.Fonts.FontPtrByName("default"))
			draw := func() []uint16 {
				pix := noximage.NewImage16(r.Data().RenderBounds())
				r.SetPixBuffer(pix)
				f.win.Draw()
				return pix.Pix
			}
			isPurple := func(pixel uint16) bool {
				r, g, b, _ := noxcolor.RGBA5551(pixel).RGBA()
				return r > g && b > g
			}
			// Use glyphs in the fixture font to verify the actual pixels of the preview.
			f.poll(&seat.TextInputEvent{Text: "a"}, &seat.TextEditEvent{Text: "B"})
			preview := draw()
			if !slices.ContainsFunc(preview, isPurple) || f.text() != "a" {
				t.Fatalf("expected a visible preview and committed text %q, got text %q", "a", f.text())
			}
			f.poll(&seat.TextEditEvent{Text: "i"})
			if equal := slices.Equal(preview, draw()); equal != (tc.password != 0) {
				t.Fatalf("composition masking changed the displayed glyphs: equal=%t", equal)
			}
			f.poll(&seat.TextInputEvent{Text: "i"})
			if f.text() != "ai" || slices.ContainsFunc(draw(), isPurple) {
				t.Fatal("committing the composition must replace the preview with the completed text")
			}
			f.poll(&seat.TextEditEvent{Text: "z"})
			f.g.Focus(nil)
			f.g.Focus(f.win)
			if f.inp.GetTextEditBuf() != "" || slices.ContainsFunc(draw(), isPurple) {
				t.Fatal("the previous composition survived a focus change")
			}
		})
	}
}

func TestEntryFieldCaretFollowsOriginalDrawCounter(t *testing.T) {
	r := listBoxTestRender(t)
	f := newEntryTextFixture(t, 0, EntryFieldData{TextCapacity: 16})
	f.g.r = r
	draw := f.win.DrawData()
	draw.SetFont(r.Fonts.FontPtrByName("default"))
	draw.SetTextColor(color.White)
	pix := noximage.NewImage16(r.Data().RenderBounds())
	r.SetPixBuffer(pix)
	d := entryFieldData(f.win)
	y := f.win.Size().Y/2 - r.FontHeight(draw.Font())/2
	for _, tc := range []struct {
		count uint8
		ink   uint16
	}{
		{0, 0}, {7, 0}, {8, 0x7fff}, {15, 0x7fff}, {16, 0}, {255, 0x7fff},
	} {
		clear(pix.Pix)
		f.g.entryCaretDrawCount_6F7B14 = tc.count
		d.CharacterInputPending = 1
		f.win.Draw()
		if got := pix.Row(y)[5]; got != tc.ink {
			t.Errorf("counter %d drew caret %#x, want %#x", tc.count, got, tc.ink)
		}
		if f.g.entryCaretDrawCount_6F7B14 != tc.count+1 || d.CharacterInputPending != 0 {
			t.Errorf("counter %d left caret counter %d and input latch %d",
				tc.count, f.g.entryCaretDrawCount_6F7B14, d.CharacterInputPending)
		}
	}
}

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
			pix := noximage.NewImage16(r.Data().RenderBounds())
			r.SetPixBuffer(pix)
			draw := WindowData{Style: StyleEntryField}
			draw.SetText(tc.label)
			draw.SetFont(r.Fonts.FontPtrByName("default"))
			draw.SetTextColor(color.White)
			draw.SetEnabledColor(noxcolor.RGB5551Color(0, 120, 0))
			draw.SetHighlightColor(noxcolor.RGB5551Color(0, 200, 0))
			draw.SetBackgroundColor(noxcolor.RGB5551Color(0, 0, 64))
			opts := EntryFieldData{TextCapacity: 10, MaxWidth: 130, MaskText: tc.password}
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
