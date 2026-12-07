package legacy

import (
	"image"
	"log/slog"
	"slices"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestRoundEndOverlayTextStaysBeforeBackgroundTable(t *testing.T) {
	const blob = 0x5D4594
	if memmap.BlobByAddr(blob) == nil {
		InitBlobData()
	}
	const textUnits = 256
	result := memmap.PtrT[[textUnits]uint16](blob, roundEndOverlayTextOffset_69A704)
	backgrounds := memmap.PtrT[[2]uint32](blob, roundEndOverlayBackgroundsOffset_69A904)
	style := memmap.PtrInt32(blob, roundEndOverlayStyleOffset_69A5C8)
	oldResult, oldBackgrounds, oldStyle := *result, *backgrounds, *style
	t.Cleanup(func() { *result, *backgrounds, *style = oldResult, oldBackgrounds, oldStyle })

	// Check the packed image slots on both pointer sizes.
	markers := [2]uint32{0x12345678, 0x87654321}
	*backgrounds = markers
	source := [textUnits + 16]uint16{}
	for i := range len(source) - 1 {
		source[i] = uint16(i + 1)
	}

	if returned := setRoundEndOverlayText_435700(&source[0], 1); returned != &result[0] {
		t.Errorf("result pointer = %p, want %p", returned, &result[0])
	}
	if result[textUnits-1] != 0 || !slices.Equal(result[:textUnits-1], source[:textUnits-1]) {
		t.Error("round-end text does not fit the PE32 result buffer")
	}
	if *backgrounds != markers || *style != 1 {
		t.Errorf("background slots = %08x and style = %d, want %08x and 1", *backgrounds, *style, markers)
	}
}

func TestNativeWrappedTextDistinguishesNullAndEmpty(t *testing.T) {
	render := noxrender.NewRender(slog.Default(), nil)
	face := &noxfont.Font{Ranges: []noxfont.Range{{
		StartChar: 'A', EndChar: 'A',
		Glyphs: []*noxfont.Bitmap{{Rect: image.Rect(0, 0, 1, 7), Stride: 1, Pix: make([]byte, 7)}},
	}}}
	empty := [1]uint16{}

	if got, status := measureWrappedTextNative_43F840(render, face, nil, 80, noxrender.TextPlain); got != (image.Point{}) || status != 0 {
		t.Fatalf("null text measured %v with status %d", got, status)
	}
	if got, status := measureWrappedTextNative_43F840(render, nil, &empty[0], 80, noxrender.TextPlain); got != (image.Point{}) || status != 0 {
		t.Fatalf("text without a font measured %v with status %d", got, status)
	}
	if got, status := measureWrappedTextNative_43F840(render, face, &empty[0], 80, noxrender.TextPlain); got != image.Pt(0, 7) || status != 1 {
		t.Fatalf("empty buffer measured %v with status %d", got, status)
	}

	originalFlags := noxflags.GetEngine()
	noxflags.UnsetEngine(noxflags.EngineNoTextRendering)
	t.Cleanup(func() {
		noxflags.UnsetEngine(noxflags.EngineNoTextRendering)
		noxflags.SetEngine(originalFlags & noxflags.EngineNoTextRendering)
	})
	bounds := wrappedTextRect(-7, 10, 80, 30)
	if got := drawWrappedTextNative_43FAF0(render, face, nil, bounds, noxrender.TextPlain); got != 0 {
		t.Fatalf("drawing a null buffer returned %d", got)
	}
	if got := drawWrappedTextNative_43FAF0(render, nil, &empty[0], bounds, noxrender.TextPlain); got != 0 {
		t.Fatalf("drawing without a font returned %d", got)
	}
	if got := drawWrappedTextNative_43FAF0(render, face, &empty[0], bounds, noxrender.TextPlain); got != 1 {
		t.Fatalf("drawing an empty buffer returned %d", got)
	}
	if got := drawStringNative_43F6E0(render, nil, &empty[0], bounds.Min, noxrender.TextPlain); got != 0 {
		t.Fatalf("drawing a line without a font returned %d", got)
	}
	noxflags.SetEngine(noxflags.EngineNoTextRendering)
	if got := drawWrappedTextNative_43FAF0(render, nil, nil, bounds, noxrender.TextPlain); got != -7 {
		t.Fatalf("disabled drawing returned %d", got)
	}
	if got := drawStringNative_43F6E0(render, nil, nil, bounds.Min, noxrender.TextPlain); got != -7 {
		t.Fatalf("disabled drawing of a line returned %d", got)
	}
}

func TestNativeBitmapTextPreservesAnIsolatedCodeUnit(t *testing.T) {
	face := &noxfont.Font{Ranges: []noxfont.Range{
		{StartChar: 0xd800, EndChar: 0xd800, Glyphs: []*noxfont.Bitmap{{
			Rect: image.Rect(0, 0, 5, 1), Stride: 1, Pix: []byte{0x08},
		}}},
		{StartChar: 0xfffd, EndChar: 0xfffd, Glyphs: []*noxfont.Bitmap{{
			Rect: image.Rect(0, 0, 1, 1), Stride: 1, Pix: []byte{0x80},
		}}},
	}}
	render := noxrender.NewRender(slog.Default(), nil)
	bounds := image.Rect(0, 0, 24, 8)
	data, free := noxrender.NewRenderData()
	defer free()
	data.SetImageClipBounds(bounds)
	data.SetTextColor(noxcolor.RGBA5551(0x7fff))
	render.SetData(data)
	pix := noximage.NewImage16(bounds)
	render.SetPixBuffer(pix)

	buffer := [...]uint16{0xd800, 0, 0xfffd}
	pos := image.Pt(2, 2)
	if size, status := measureWrappedTextNative_43F840(render, face, &buffer[0], 0, noxrender.TextPlain); size != image.Pt(6, 1) || status != 1 {
		t.Fatalf("isolated code unit measured %v with status %d", size, status)
	}
	if end := drawStringNative_43F6E0(render, face, &buffer[0], pos, noxrender.TextPlain); end != 8 {
		t.Fatalf("isolated code unit ended at %d", end)
	}
	if row := pix.Row(pos.Y); row[pos.X] != 0 || row[pos.X+4] != 0x7fff {
		t.Fatalf("unexpected glyph pixels %v", row[pos.X:pos.X+5])
	}
}
