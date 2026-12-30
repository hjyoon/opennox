package noxrender

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"log/slog"
	"os"
	"slices"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/noximage"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func TestTextDrawOriginalReturnValues(t *testing.T) {
	const disabledFlag = noxflags.EngineNoTextRendering
	wasDisabled := noxflags.HasEngine(disabledFlag)
	noxflags.UnsetEngine(disabledFlag)
	t.Cleanup(func() {
		if wasDisabled {
			noxflags.SetEngine(disabledFlag)
		} else {
			noxflags.UnsetEngine(disabledFlag)
		}
	})

	render := NewRender(slog.Default(), nil)
	render.SetData(newRenderData(80, 60))
	render.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 80, 60)))
	pos := image.Pt(37, 23)
	rect := image.Rectangle{Min: pos, Max: image.Pt(75, 55)}
	glyph := &noxfont.Bitmap{Rect: image.Rect(0, 0, 5, 5), Stride: 1, Pix: []byte{0, 0, 0x20, 0, 0}}
	face := &noxfont.Font{Ranges: []noxfont.Range{{StartChar: 'A', EndChar: 'A', Glyphs: []*noxfont.Bitmap{glyph}}}}

	for _, tc := range []struct {
		name    string
		single  func(font.Face, string, image.Point) int
		wrapped func(font.Face, string, image.Rectangle) int
	}{
		{"plain", render.DrawString, render.DrawStringWrapped},
		{"highlight", render.DrawStringHL, render.DrawStringWrappedHL},
		{"bold", render.DrawStringStyle, render.DrawStringWrappedStyle},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.single(nil, "A", pos); got != 0 {
				t.Errorf("single line without a font returned %d, GAME.EXE returned 0", got)
			}
			if got := tc.wrapped(nil, "A", rect); got != 0 {
				t.Errorf("wrapped text without a font returned %d, GAME.EXE returned 0", got)
			}
			for _, text := range []string{"", "A", "A\nA"} {
				if got := tc.wrapped(face, text, rect); got != 1 {
					t.Errorf("wrapped text %q returned %d, GAME.EXE returned 1", text, got)
				}
			}
			noxflags.SetEngine(disabledFlag)
			defer noxflags.UnsetEngine(disabledFlag)
			if got := tc.single(nil, "A", pos); got != pos.X {
				t.Errorf("single line with drawing disabled returned %d, want %d", got, pos.X)
			}
			if got := tc.wrapped(face, "A", rect); got != pos.X {
				t.Errorf("wrapped text with drawing disabled returned %d, want %d", got, pos.X)
			}
		})
	}
	if got := render.DrawStringWrappedUTF16(face, nil, rect, TextPlain); got != 0 {
		t.Errorf("null wrapped text returned %d, GAME.EXE returned 0", got)
	}
	if got := render.DrawStringWrappedUTF16(face, []uint16{0}, rect, TextPlain); got != 1 {
		t.Errorf("empty wide text returned %d, GAME.EXE returned 1", got)
	}
}

func TestHighlightedTextRestoresPackedColor(t *testing.T) {
	type highlightCase struct {
		Kind                  string
		Main, Shade, Restored uint32
	}
	cases := []highlightCase{
		{"single", 0x80007fff, 0x03e0001f, 0x80007fff},
		{"wrapped", 0x80007fff, 0x03e0001f, 0x80007fff},
	}
	if path := os.Getenv("NOX_ORIGINAL_HIGHLIGHT_COLOR"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		cases = nil
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE text highlight fixture")
		}
	}

	bounds := image.Rect(0, 0, 60, 30)
	frame := noximage.NewImage16(bounds)
	render := NewRender(slog.Default(), nil)
	data := newRenderData(bounds.Dx(), bounds.Dy())
	render.SetData(data)
	render.SetPixBuffer(frame)
	glyph := &noxfont.Bitmap{Rect: image.Rect(0, 0, 5, 5), Stride: 1, Pix: []byte{0, 0, 0x20, 0, 0}}
	face := &noxfont.Font{Ranges: []noxfont.Range{{StartChar: 'A', EndChar: 'A', Glyphs: []*noxfont.Bitmap{glyph}}}}
	pos := image.Pt(10, 11)
	for _, tc := range cases {
		clear(frame.Pix)
		data.SetTextColorPacked(tc.Main)
		data.primitiveColor = tc.Shade
		switch tc.Kind {
		case "single":
			render.DrawStringHL(face, "A", pos)
		case "wrapped":
			render.DrawStringWrappedHL(face, "A", image.Rectangle{Min: pos, Max: pos.Add(image.Pt(40, 0))})
		default:
			t.Fatalf("unknown GAME.EXE highlight kind %q", tc.Kind)
		}
		if got := data.TextColorPacked(); got != tc.Restored {
			t.Errorf("%s highlight restored color %#x, GAME.EXE %#x", tc.Kind, got, tc.Restored)
		}
		if main, shade := frame.Row(13)[12], frame.Row(14)[13]; main != uint16(tc.Main) || shade != uint16(tc.Shade) {
			t.Errorf("%s highlight pixels %#x/%#x, want %#x/%#x", tc.Kind, main, shade, uint16(tc.Main), uint16(tc.Shade))
		}
	}
	if !t.Failed() {
		t.Logf("matched %d highlighted text color sequences", len(cases))
	}
}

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
	data.SetClip(true)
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

func TestBitmapTextPreservesPackedInkAndSmoothing(t *testing.T) {
	bitmap := &noxfont.Bitmap{
		Rect: image.Rect(0, 0, 5, 5), Stride: 1, Pix: []byte{0, 0, 0x20, 0, 0},
	}
	face := &noxfont.Font{Ranges: []noxfont.Range{{StartChar: 'A', EndChar: 'A', Glyphs: []*noxfont.Bitmap{bitmap}}}}
	bounds := image.Rect(0, 0, 9, 9)
	r := NewRender(slog.Default(), nil)
	data := newRenderData(bounds.Dx(), bounds.Dy())
	data.SetImageClipBounds(image.Rect(5, 3, 8, 6))
	const ink = 0xffff
	data.SetTextColor(noxcolor.RGBA5551(ink))
	r.SetData(data)
	pix := noximage.NewImage16(bounds)
	r.SetPixBuffer(pix)
	origin := image.Pt(2, 2)

	for _, tc := range []struct {
		name         string
		clip, smooth bool
		stroke, edge uint16
	}{
		{"packed stroke with clip disabled", false, false, ink, 0},
		{"smoothed and repainted stroke", false, true, ink, 0x0842},
		{"clipped stroke", true, true, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clear(pix.Pix)
			data.SetClip(tc.clip)
			r.SetTextSmooting(tc.smooth)
			if got := r.DrawString(face, "A", origin); got != 8 {
				t.Fatalf("pen X = %d, want 8", got)
			}
			if stroke, edge := pix.Row(4)[4], pix.Row(3)[3]; stroke != tc.stroke || edge != tc.edge {
				t.Fatalf("stroke and edge = %#04x, %#04x, want %#04x, %#04x", stroke, edge, tc.stroke, tc.edge)
			}
		})
	}
}

func TestBitmapTextMissingGlyphUsesOriginalCopyCounter(t *testing.T) {
	bitmap := &noxfont.Bitmap{
		Rect: image.Rect(0, 0, 5, 5), Stride: 1, Pix: []byte{0, 0, 0x20, 0, 0},
	}
	face := &noxfont.Font{Ranges: []noxfont.Range{{StartChar: '?', EndChar: '?', Glyphs: []*noxfont.Bitmap{bitmap}}}}
	var copies uint32
	r := NewRender(slog.Default(), nil)
	r.BindBackBufferCopyCounter(&copies)
	data := newRenderData(9, 9)
	data.SetTextColor(noxcolor.RGBA5551(0x7fff))
	r.SetData(data)
	pix := noximage.NewImage16(image.Rect(0, 0, 9, 9))
	r.SetPixBuffer(pix)

	for _, tc := range []struct {
		copies       uint32
		label        string
		smooth       bool
		stroke, edge uint16
	}{
		{7, "☃", false, 0x7fff, 0},
		{8, "☃", false, 0x2aaa, 0},
		{15, "?", false, 0x7fff, 0},
		{15, "☃", true, 0x7fff, 0},
		{16, "☃", true, 0x7fff, 0x0842},
	} {
		clear(pix.Pix)
		copies = tc.copies
		r.SetTextSmooting(tc.smooth)
		r.DrawString(face, tc.label, image.Pt(2, 2))
		if stroke, edge := pix.Row(4)[4], pix.Row(3)[3]; stroke != tc.stroke || edge != tc.edge {
			t.Errorf("%q after %d copies with smoothing=%t: got %#04x, %#04x, want %#04x, %#04x",
				tc.label, copies, tc.smooth, stroke, edge, tc.stroke, tc.edge)
		}
	}
}

func TestLocalizedBitmapTextSeparatesLineAndGlyphHeight(t *testing.T) {
	r := NewRender(slog.Default(), nil)
	for _, tc := range []struct {
		language, lineHeight, spaceWidth, fullWidthSpaceWidth int
	}{
		{0, 2, 4, 0},
		{bitmapFontKorean, 3, 4, 8},
		{bitmapFontChinese, 3, 5, 0},
	} {
		space := &noxfont.Bitmap{Rect: image.Rect(0, 0, 4, 2), Stride: 1, Pix: []byte{0, 0}}
		letter := &noxfont.Bitmap{Rect: image.Rect(0, 0, 4, 2), Stride: 1, Pix: []byte{0x80, 0x80}}
		fullWidthSpace := &noxfont.Bitmap{Rect: image.Rect(0, 0, 0, 2), Stride: 1, Pix: []byte{0, 0}}
		face := localizeBitmapFont_43F5A3(&noxfont.Font{Ranges: []noxfont.Range{
			{StartChar: ' ', EndChar: ' ', Glyphs: []*noxfont.Bitmap{space}},
			{StartChar: 'A', EndChar: 'A', Glyphs: []*noxfont.Bitmap{letter}},
			{StartChar: '\u3000', EndChar: '\u3000', Glyphs: []*noxfont.Bitmap{fullWidthSpace}},
		}}, tc.language)
		if glyphHeight, lineHeight := face.Metrics().CapHeight.Round(), r.FontHeight(face); glyphHeight != 2 || lineHeight != tc.lineHeight {
			t.Errorf("language %d glyph height=%d, line height=%d, want 2 and %d", tc.language, glyphHeight, lineHeight, tc.lineHeight)
		}
		if width, wideWidth := space.Rect.Dx(), fullWidthSpace.Rect.Dx(); width != tc.spaceWidth || wideWidth != tc.fullWidthSpaceWidth {
			t.Errorf("language %d space widths=%d and %d, want %d and %d", tc.language, width, wideWidth, tc.spaceWidth, tc.fullWidthSpaceWidth)
		}
		if got, want := r.GetStringSizeWrapped(face, "A\nA", 0), image.Pt(5, 2*tc.lineHeight); got != want {
			t.Errorf("language %d two lines measured %v, want %v", tc.language, got, want)
		}
	}
}

func TestKoreanFullWidthSpaceUsesFontHeaderWhenASCIISpaceIsMissing(t *testing.T) {
	const fallbackWidth = 0x010e
	const ideographicSpace = 0x3000

	for _, format := range []string{"classic", "versioned"} {
		t.Run(format, func(t *testing.T) {
			var header, fontRange []byte
			if format == "classic" {
				header = make([]byte, 76)
				binary.LittleEndian.PutUint16(header[0:], fallbackWidth)
				binary.LittleEndian.PutUint16(header[2:], 2) // Glyph row stride.
				binary.LittleEndian.PutUint16(header[4:], 2) // Glyph height.
				binary.LittleEndian.PutUint16(header[6:], 1)
				binary.LittleEndian.PutUint32(header[72:], 5) // Glyph record size.
				fontRange = header[8:16]
			} else {
				header = make([]byte, 36)
				copy(header, "tNoF")
				binary.LittleEndian.PutUint32(header[4:], 5) // Header word skipped by GAME.EXE.
				binary.LittleEndian.PutUint32(header[8:], fallbackWidth)
				binary.LittleEndian.PutUint32(header[12:], 2)
				binary.LittleEndian.PutUint32(header[16:], 2)
				binary.LittleEndian.PutUint32(header[20:], 1)
				binary.LittleEndian.PutUint32(header[24:], 5)
				fontRange = header[28:36]
			}
			binary.LittleEndian.PutUint16(fontRange[4:], ideographicSpace)
			binary.LittleEndian.PutUint16(fontRange[6:], ideographicSpace)
			bitmap, err := noxfont.Decode(bytes.NewReader(append(header, 4, 0, 0, 0, 0)))
			if err != nil {
				t.Fatal(err)
			}
			localizeBitmapFont_43F5A3(bitmap, bitmapFontKorean)
			if got := bitmap.Char16(ideographicSpace).Rect.Dx(); got != 14 {
				t.Fatalf("ideographic space width = %d, want low byte of header width (14)", got)
			}
		})
	}
}

func TestBitmapTextUsesUTF16GlyphBoundaries(t *testing.T) {
	r := NewRender(slog.Default(), nil)
	bounds := image.Rect(0, 0, 40, 42)
	data := newRenderData(bounds.Dx(), bounds.Dy())
	data.SetTextColor(noxcolor.RGBA5551(0x7fff))
	r.SetData(data)
	face := wrappedTextTestFont()
	got, want := noximage.NewImage16(bounds), noximage.NewImage16(bounds)
	origin := image.Pt(2, 2)

	r.SetPixBuffer(got)
	if end := r.DrawString(face, "A🙂B", origin); end != origin.X+20 {
		t.Fatalf("plain text pen X = %d, want %d", end, origin.X+20)
	}
	for _, width := range []int{0, 5, 10, 15} {
		rect := image.Rectangle{Min: origin, Max: origin.Add(image.Pt(width, 35))}
		if size, reference := r.GetStringSizeWrapped(face, "A🙂B", width), r.GetStringSizeWrapped(face, "A??B", width); size != reference {
			t.Errorf("wrap width %d measured %v, want %v", width, size, reference)
		}
		clear(got.Pix)
		clear(want.Pix)
		r.SetPixBuffer(got)
		end := r.DrawStringWrapped(face, "A🙂B", rect)
		r.SetPixBuffer(want)
		if reference := r.DrawStringWrapped(face, "A??B", rect); end != reference || !slices.Equal(got.Pix, want.Pix) {
			t.Errorf("wrap width %d differs from the two WCHAR replacements", width)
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

func wrappedTextTestFont() *noxfont.Font {
	space := &noxfont.Bitmap{Rect: image.Rect(0, 0, 1, 7), Stride: 1, Pix: make([]byte, 7)}
	letter := &noxfont.Bitmap{
		Rect: image.Rect(0, 0, 4, 7), Stride: 1,
		Pix: []byte{0x90, 0x60, 0xf0, 0x90, 0x90, 0x90, 0x90},
	}
	unknown := &noxfont.Bitmap{
		Rect: image.Rect(0, 0, 4, 7), Stride: 1,
		Pix: []byte{0xf0, 0x10, 0x30, 0x20, 0x20, 0, 0x20},
	}
	return &noxfont.Font{Ranges: []noxfont.Range{
		{StartChar: ' ', EndChar: ' ', Glyphs: []*noxfont.Bitmap{space}},
		{StartChar: '?', EndChar: '?', Glyphs: []*noxfont.Bitmap{unknown}},
		{StartChar: 'A', EndChar: 'D', Glyphs: []*noxfont.Bitmap{letter, letter, letter, letter}},
	}}
}

func TestWrappedTextMeasuresOriginalBreaks(t *testing.T) {
	r := NewRender(slog.Default(), nil)
	r.SetTabWidth(16)
	face := wrappedTextTestFont()
	for _, tc := range []struct {
		text  string
		limit int
		want  image.Point
	}{
		{"", 0, image.Pt(0, 7)},
		{"ABCD", 10, image.Pt(10, 14)},
		{"A\t", 0, image.Pt(5, 7)},
		{"A\tB", 0, image.Pt(21, 7)},
		{"A\r\nB", 0, image.Pt(5, 14)},
		{"A\x00B", 0, image.Pt(5, 7)},
		{"A", 1, image.Pt(5, 7)},
	} {
		if got := r.GetStringSizeWrapped(face, tc.text, tc.limit); got != tc.want {
			t.Errorf("%q with width %d measured %v, want %v", tc.text, tc.limit, got, tc.want)
		}
	}
}

func TestWrappedTextDrawsOriginalHardBreakAndBoldWidth(t *testing.T) {
	r := NewRender(slog.Default(), nil)
	bounds := image.Rect(0, 0, 100, 60)
	data := newRenderData(bounds.Dx(), bounds.Dy())
	r.SetData(data)
	data.SetImageClipBounds(bounds)
	data.SetTextColor(noxcolor.RGB5551Color(255, 255, 255))
	face := wrappedTextTestFont()
	pix, want := noximage.NewImage16(bounds), noximage.NewImage16(bounds)
	origin := image.Pt(13, 8)
	r.SetPixBuffer(pix)
	r.DrawStringWrapped(face, "ABCD", image.Rectangle{Min: origin, Max: origin.Add(image.Pt(7, 0))})
	r.SetPixBuffer(want)
	r.DrawString(face, "A", origin.Add(image.Pt(0, 7)))
	r.DrawString(face, "B", origin.Add(image.Pt(0, 14)))
	r.DrawString(face, "CD", origin.Add(image.Pt(0, 21)))
	if !slices.Equal(pix.Pix, want.Pix) {
		t.Fatal("hard-break glyphs differ from the original row positions")
	}

	clear(pix.Pix)
	clear(want.Pix)
	r.SetPixBuffer(pix)
	r.DrawStringWrappedStyle(face, "A B", image.Rectangle{Min: origin, Max: origin.Add(image.Pt(15, 0))})
	r.SetPixBuffer(want)
	r.DrawStringStyle(face, "A B", origin)
	if !slices.Equal(pix.Pix, want.Pix) {
		t.Fatal("bold passes used different wrap widths")
	}

	clear(pix.Pix)
	clear(want.Pix)
	r.SetPixBuffer(pix)
	r.DrawStringWrapped(face, "A☃B", image.Rectangle{Min: origin, Max: origin.Add(image.Pt(30, 0))})
	r.SetPixBuffer(want)
	r.DrawString(face, "A?B", origin)
	if !slices.Equal(pix.Pix, want.Pix) {
		t.Fatal("a missing glyph differs from the original question-mark replacement")
	}
}
