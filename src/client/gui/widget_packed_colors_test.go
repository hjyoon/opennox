package gui

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
	"unicode/utf16"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestPackedWidgetColorsAgainstGameEXE(t *testing.T) {
	type drawOp struct {
		Kind                string
		Color               uint32
		Coords              [4]int
		Text                string
		Smooth              bool
		Clip, PrimitiveClip [4]int
	}
	type drawCase struct {
		Kind                           string
		Palette                        [8]uint32
		Enabled, Caption, Center, Glow bool
		Smooth, StartSmooth            bool
		Focused, Mask, Composition     bool
		Chosen                         bool
		State                          uint32
		Percent                        int
		Ops                            []drawOp
		FinalText, FinalPrimitive      uint32
		FinalClip, FinalPrimitiveClip  [4]int
	}
	const initialText, initialPrimitive = 0x02010302, 0x741f7c1f
	const x, y, width, height = 13, 13, 64, 32
	const red, green, blue, white = 0x80007c00, 0x800003e0, 0x8000001f, 0x80007fff
	palette := [8]uint32{red, green, blue, 0x80004210, 0x80007c1f, white}
	editablePalette := [8]uint32{0x001f7c00, 0x7fe003e0, 0x4210001f, 0x03e07c1f, 0x00007c00, 0x03e07fff, 0x0000001f, 0x42107fff}
	bounds := [4]int{x, y, width, height}
	rowsClip, rowsPrimitiveClip := [4]int{13, 13, 77, 45}, [4]int{13, 13, 76, 44}
	cases := []drawCase{
		{Kind: "window", Palette: palette, Enabled: true, FinalText: initialText, FinalPrimitive: red,
			Ops: []drawOp{{Kind: "fill", Color: red, Coords: bounds}}},
		{Kind: "image-label", Palette: palette, Enabled: true, Caption: true, FinalText: white, FinalPrimitive: initialPrimitive,
			Ops: []drawOp{{Kind: "text", Color: white, Coords: [4]int{15, 26, 64, 0}, Text: "Nox"}}},
		{Kind: "progress", Palette: palette, Enabled: true, Percent: 35, FinalText: white, FinalPrimitive: green,
			Ops: []drawOp{
				{Kind: "fill", Color: red, Coords: bounds},
				{Kind: "fill", Color: blue, Coords: [4]int{13, 13, 22, 32}},
				{Kind: "text", Color: white, Coords: [4]int{35, 27, 64, 0}, Text: "35%"},
				{Kind: "border", Color: green, Coords: bounds},
			}},
		{Kind: "image-entry", Palette: editablePalette, Enabled: true, State: 2, Focused: true,
			FinalText: 0x60186018, FinalPrimitive: editablePalette[5],
			Ops: []drawOp{
				{Kind: "text", Color: editablePalette[5], Coords: [4]int{18, 26, 64, 0}, Text: "Nox"},
				{Kind: "fill", Color: editablePalette[5], Coords: [4]int{36, 26, 2, 7}},
			}},
		{Kind: "list", Palette: editablePalette, Enabled: true, State: 2, Chosen: true,
			FinalText: editablePalette[7], FinalPrimitive: editablePalette[4],
			Ops: []drawOp{
				{Kind: "fill", Color: editablePalette[0], Coords: bounds},
				{Kind: "border", Color: editablePalette[2], Coords: bounds},
				{Kind: "text", Color: editablePalette[6], Coords: [4]int{18, 15, 57, 8}, Text: "A", Clip: rowsClip, PrimitiveClip: rowsPrimitiveClip},
				{Kind: "fill", Color: editablePalette[4], Coords: [4]int{13, 21, 64, 8}, Clip: rowsClip, PrimitiveClip: rowsPrimitiveClip},
				{Kind: "text", Color: editablePalette[7], Coords: [4]int{18, 23, 57, 8}, Text: "Z", Clip: rowsClip, PrimitiveClip: rowsPrimitiveClip},
			}},
	}
	if path := os.Getenv("NOX_ORIGINAL_PACKED_WIDGET_COLORS"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		cases = nil
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE packed widget color fixture")
		}
	}

	r := listBoxTestRender(t)
	g := New(r)
	defer func() { g.DestroyAll(); g.alloc.Free() }()
	data := r.Data()
	canvas, primitiveBounds := image.Rect(0, 0, 96, 64), image.Rect(0, 0, 95, 63)
	data.SetRenderBounds(canvas)
	data.SetClip(true)
	face := r.Fonts.DefaultFont()
	frame, reference := noximage.NewImage16(canvas), noximage.NewImage16(canvas)
	clipRect := func(values [4]int, fallback image.Rectangle) image.Rectangle {
		if values == [4]int{} {
			return fallback
		}
		return image.Rect(values[0], values[1], values[2], values[3])
	}
	differences, pixels, calls, maskedPreviews := 0, 0, 0, 0
	differencesByKind := make(map[string]int)
	for _, tc := range cases {
		var flags StatusFlags
		if tc.Enabled {
			flags |= StatusEnabled
		}
		if tc.Smooth {
			flags |= StatusSmoothText
		}
		draw := WindowData{
			StateFlags: tc.State, BgColorVal: tc.Palette[0], EnColorVal: tc.Palette[1],
			HlColorVal: tc.Palette[2], DisColorVal: tc.Palette[3], SelColorVal: tc.Palette[4], TextColorVal: tc.Palette[5],
		}
		draw.SetFont(r.Fonts.FontPtrByName("default"))
		var win *Window
		switch tc.Kind {
		case "window":
			win = g.NewWindowRaw(nil, flags, x, y, width, height, nil)
			win.CopyDrawData(&draw)
			win.SetDraw(nil)
		case "label", "image-label":
			if tc.Kind == "image-label" {
				flags |= StatusImage
			}
			draw.Style = StyleStaticText
			options := StaticTextData{}
			if tc.Caption {
				options.Text = alloc.InternCString16("Nox")
			}
			if tc.Center {
				options.Center = 1
			}
			if tc.Glow {
				options.Glow = 1
			}
			win = g.NewStaticTextRaw(nil, flags, x, y, width, height, &draw, &options)
		case "progress":
			draw.Style = StyleProgressBar
			win = NewProgressBarRaw(g, nil, flags, x, y, width, height, &draw)
			win.DispatchWindowMessage(AsWindowEvent(progressBarSetValueEvent, uintptr(tc.Percent), 0))
		case "entry", "image-entry":
			if tc.Kind == "image-entry" {
				flags |= StatusImage
			}
			draw.Style = StyleEntryField
			if tc.Caption {
				draw.SetText("Entry")
			}
			options := EntryFieldData{TextCapacity: 32}
			if tc.Mask {
				options.MaskText = 1
			}
			win = NewEntryFieldRaw(g, nil, flags, x, y, width, height, &draw, &options)
			SetEntryFieldValue(win, "Nox")
			if tc.Composition {
				entryFieldData(win).Text[entryFieldTextBlockUnits] = 'Z'
			}
			if tc.Focused {
				g.focused = win
			}
			g.entryCaretDrawCount_6F7B14 = 8
		case "list", "image-list":
			if tc.Kind == "image-list" {
				flags |= StatusImage
			}
			draw.Style = StyleScrollListBox
			if tc.Caption {
				draw.SetText("Title")
			}
			win = NewScrollListBoxRaw(g, nil, flags, x, y, width, height, &draw, &ScrollListBoxData{Capacity: 2, LineHeight: 7})
			list := scrollListBoxData(win)
			list.ItemCount, list.ViewportHeight = 2, height
			list.ContentHeight = 16
			items := scrollListBoxItems(list)
			for i, char := range []uint16{'A', 'Z'} {
				items[i].Text[0], items[i].TextColor = char, tc.Palette[6+i]
				items[i].LineHeight, items[i].ContentBottom = 7, uint32((i+1)*8)
			}
			if tc.Chosen {
				scrollListBoxSetSelection(win, 1)
			}
		default:
			t.Fatalf("unknown GAME.EXE widget %q", tc.Kind)
		}
		clear(frame.Pix)
		r.SetPixBuffer(frame)
		data.SetImageClipBounds(canvas)
		data.SetPrimitiveClipBounds(primitiveBounds)
		data.SetTextColorPacked(initialText)
		data.SetColor2Packed(initialPrimitive)
		r.SetTextSmooting(tc.StartSmooth)
		win.Draw()
		text, primitive := data.TextColorPacked(), data.Color2Packed()
		stateDiffers := text != tc.FinalText || primitive != tc.FinalPrimitive ||
			data.ImageClipBounds() != clipRect(tc.FinalClip, canvas) ||
			data.PrimitiveClipBounds() != clipRect(tc.FinalPrimitiveClip, primitiveBounds)
		g.focused = nil
		win.Destroy()
		g.FreeDestroyed()

		// The reference traces the original callbacks at the text and primitive
		// boundaries. Replay them with the same Go font and framebuffer.
		clear(reference.Pix)
		r.SetPixBuffer(reference)
		for _, op := range tc.Ops {
			data.SetImageClipBounds(clipRect(op.Clip, canvas))
			data.SetPrimitiveClipBounds(clipRect(op.PrimitiveClip, primitiveBounds))
			r.SetTextSmooting(op.Smooth)
			px, py, w, h := op.Coords[0], op.Coords[1], op.Coords[2], op.Coords[3]
			switch op.Kind {
			case "fill":
				r.DrawRectFilledOpaquePacked(px, py, w, h, op.Color)
			case "border":
				r.DrawBorderPacked(px, py, w, h, op.Color)
			case "text":
				data.SetTextColorPacked(op.Color)
				pos := image.Pt(px, py)
				text := op.Text
				// OpenNox also masks the composition in a password field (G395).
				if tc.Mask && tc.Composition && text == "Z" {
					text = "*"
					maskedPreviews++
				}
				r.DrawStringWrappedUTF16(face, utf16.Encode([]rune(text)),
					image.Rectangle{Min: pos, Max: pos.Add(image.Pt(w, h))}, noxrender.TextPlain)
			default:
				t.Fatalf("unknown GAME.EXE draw call %q", op.Kind)
			}
		}
		pixels += len(frame.Pix)
		calls += len(tc.Ops)
		pixelDifference := !slices.Equal(frame.Pix, reference.Pix)
		if stateDiffers || pixelDifference {
			differences++
			differencesByKind[tc.Kind]++
			if differencesByKind[tc.Kind] <= 2 {
				t.Logf("%s palette %08x state %#x: colors %08x/%08x, GAME.EXE %08x/%08x, pixel difference %t",
					tc.Kind, tc.Palette, tc.State, text, primitive, tc.FinalText, tc.FinalPrimitive, pixelDifference)
			}
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d widget draws differ from GAME.EXE: %v", differences, len(cases), differencesByKind)
	}
	t.Logf("matched %d widget draws and %d referenced calls across %d pixel positions", len(cases), calls, pixels)
	if maskedPreviews != 0 {
		t.Logf("retained OpenNox masking in %d password composition draws", maskedPreviews)
	}
}
