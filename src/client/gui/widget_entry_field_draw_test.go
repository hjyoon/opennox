package gui

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/libs/client/seat"
	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/datapath"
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

func TestEntryFieldDrawOriginal(t *testing.T) {
	type spriteDraw struct {
		Background bool
		X, Y       int
	}
	type drawCase struct {
		Name                        string
		Image, Enabled, Caption     bool
		TextVisible, Missing, Focus bool
		Caret, ResultCaret          uint8
		Offset                      [2]int
		Sprites                     []spriteDraw
		ResultText, ResultPrimitive uint32
	}
	const (
		startText      = 0x02000200
		startPrimitive = 0x7c1f7c1f
	)
	const compositionColor = 0x60186018
	cases := []drawCase{{
		Name: "image-uses-window-origin", Image: true, Enabled: true, Caption: true, TextVisible: true,
		Caret: 8, ResultCaret: 8, Offset: [2]int{9, -6}, Sprites: []spriteDraw{{true, 32, 41}},
		ResultText: compositionColor, ResultPrimitive: startPrimitive,
	}, {
		Name: "caret-sets-primitive-color", Enabled: true, Focus: true, TextVisible: true,
		Caret: 8, ResultCaret: 9, ResultText: compositionColor, ResultPrimitive: 0x7fff7fff,
	}}
	if file := os.Getenv("NOX_ORIGINAL_ENTRY_DRAW"); file != "" {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var native []drawCase
		if err := json.Unmarshal(raw, &native); err != nil {
			t.Fatal(err)
		}
		if len(native) == 0 {
			t.Fatal("empty GAME.EXE entry draw fixture")
		}
		cases = append(cases, native...)
	}
	r := listBoxTestRender(t)
	t.Cleanup(r.Bag.Free)
	const spriteDir = "auxdir"
	if err := os.Mkdir(datapath.Data(spriteDir), 0755); err != nil {
		t.Fatal(err)
	}
	for name, rgb := range map[string][3]byte{
		"entry.pcx": {248, 0, 0}, "disabled.pcx": {0, 248, 0},
	} {
		// A 2 by 2 indexed PCX with the transparent key in its top-left corner.
		pcx := make([]byte, 128+4+1+768)
		copy(pcx, []byte{10, 5, 1, 8})
		binary.LittleEndian.PutUint16(pcx[8:], 1)
		binary.LittleEndian.PutUint16(pcx[10:], 1)
		pcx[65] = 1
		binary.LittleEndian.PutUint16(pcx[66:], 2)
		copy(pcx[128:], []byte{0, 1, 1, 1, 0x0c})
		copy(pcx[136:], rgb[:])
		if err := os.WriteFile(datapath.Data(filepath.Join(spriteDir, name)), pcx, 0600); err != nil {
			t.Fatal(err)
		}
	}
	bg := r.Bag.LoadExternalImage(3, "entry.pcx")
	disabled := r.Bag.LoadExternalImage(3, "disabled.pcx")
	if bg == nil || disabled == nil {
		t.Fatal("entry sprites did not load")
	}
	g := New(r)
	t.Cleanup(g.DestroyAll)
	parent := g.NewWindowRaw(nil, StatusEnabled, 19, 23, 150, 40, nil)
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			pix := noximage.NewImage16(r.Data().RenderBounds())
			r.SetPixBuffer(pix)
			var imagePositions []image.Point
			r.OnImageDrawBounds = func(pos, _ image.Point) {
				imagePositions = append(imagePositions, pos)
			}
			draw := WindowData{
				Style: StyleEntryField, TextColorVal: 0x80000000, BgColorVal: 0x7c007c00,
				EnColorVal: 0x001f001f, HlColorVal: 0x03e003e0, DisColorVal: 0x42104210,
			}
			draw.SetImagePoint(image.Pt(tc.Offset[0], tc.Offset[1]))
			if !tc.Missing {
				draw.SetBackgroundImage(bg)
				draw.SetDisabledImage(disabled)
			}
			if tc.TextVisible {
				draw.SetTextColor(color.White)
			}
			if tc.Caption {
				draw.SetText("Entry")
			}
			draw.SetFont(r.Fonts.FontPtrByName("default"))
			var flags StatusFlags
			if tc.Image {
				flags |= StatusImage
			}
			if tc.Enabled {
				flags |= StatusEnabled
			}
			win := NewEntryFieldRaw(g, parent, flags, 13, 18, 110, 25, &draw, &EntryFieldData{TextCapacity: 32})
			t.Cleanup(func() {
				g.Focus(nil)
				win.Destroy()
				g.FreeDestroyed()
			})
			SetEntryFieldValue(win, "Nox")
			if tc.Focus {
				g.Focus(win)
			}
			r.Data().SetTextColor(noxcolor.RGBA5551(startText >> 16))
			r.Data().SetColor2(noxcolor.RGBA5551(startPrimitive >> 16))
			g.entryCaretDrawCount_6F7B14 = tc.Caret
			win.Draw()

			if len(imagePositions) != len(tc.Sprites) {
				t.Fatalf("sprite count = %d, GAME.EXE %d", len(imagePositions), len(tc.Sprites))
			}
			for i, sprite := range tc.Sprites {
				wantPos := image.Pt(sprite.X, sprite.Y)
				if got := imagePositions[i]; got != wantPos {
					t.Fatalf("sprite origin = %v, GAME.EXE %v", got, wantPos)
				}
				wantInk := uint16(noxcolor.RGB5551Color(0, 248, 0))
				if sprite.Background {
					wantInk = uint16(noxcolor.RGB5551Color(248, 0, 0))
				}
				if got := pix.Row(wantPos.Y)[wantPos.X+1]; got != wantInk {
					t.Fatalf("sprite pixel = %#x, want %#x", got, wantInk)
				}
			}
			text := uint16(noxcolor.ToRGBA5551Color(r.Data().TextColor()))
			primitive := uint16(noxcolor.ToRGBA5551Color(r.Data().Color2()))
			if text != uint16(tc.ResultText) || primitive != uint16(tc.ResultPrimitive) || g.entryCaretDrawCount_6F7B14 != tc.ResultCaret {
				t.Fatalf("renderer state = %#x/%#x/%d, GAME.EXE %#x/%#x/%d", text, primitive,
					g.entryCaretDrawCount_6F7B14, uint16(tc.ResultText), uint16(tc.ResultPrimitive), tc.ResultCaret)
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
