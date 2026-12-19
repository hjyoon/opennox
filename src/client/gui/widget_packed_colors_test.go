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
		Palette                        [6]uint32
		Enabled, Caption, Center, Glow bool
		Smooth, StartSmooth            bool
		State                          uint32
		Percent                        int
		Ops                            []drawOp
		FinalText, FinalPrimitive      uint32
		FinalClip, FinalPrimitiveClip  [4]int
	}
	const initialText, initialPrimitive = 0x02010302, 0x741f7c1f
	const x, y, width, height = 13, 13, 64, 32
	const red, green, blue, white = 0x80007c00, 0x800003e0, 0x8000001f, 0x80007fff
	palette := [6]uint32{red, green, blue, 0x80004210, 0x80007c1f, white}
	bounds := [4]int{x, y, width, height}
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
	differences, pixels, calls := 0, 0, 0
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
				r.DrawStringWrappedUTF16(face, utf16.Encode([]rune(op.Text)),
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
			if differences <= 6 {
				t.Logf("%s palette %08x state %#x: colors %08x/%08x, GAME.EXE %08x/%08x, pixel difference %t",
					tc.Kind, tc.Palette, tc.State, text, primitive, tc.FinalText, tc.FinalPrimitive, pixelDifference)
			}
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d widget draws differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d widget draws and %d referenced calls across %d pixel positions", len(cases), calls, pixels)
}
