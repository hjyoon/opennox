package noxrender

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
)

func TestPackedPrimitivesAgainstGameEXE(t *testing.T) {
	const width, height = 16, 8
	const primary, initial = 0x02660266, 0x2424
	const red, green = 0x7c00, 0x03e0
	const packed = green<<16 | red

	type primitiveCase struct {
		Kind               string
		Geometry, Clip     [4]int
		Clipping           bool
		Alpha              bool
		AlphaByte          uint8
		Stride             int
		Packed             uint32
		Primary, Secondary uint32
		Pixels             []uint16
	}
	seed := func(pixels []uint16) {
		for i := range pixels {
			pixels[i] = initial
		}
	}
	makeCase := func(kind string, geometry [4]int, stride int) primitiveCase {
		pixels := make([]uint16, stride*height)
		seed(pixels)
		return primitiveCase{Kind: kind, Geometry: geometry, Clip: [4]int{0, 0, width, height}, Stride: stride,
			Packed: packed, Primary: primary, Secondary: packed, Pixels: pixels}
	}
	fill := makeCase("fill", [4]int{1, 1, 3, 2}, width)
	for y := 1; y < 3; y++ {
		copy(fill.Pixels[y*width+1:], []uint16{red, green, red})
	}
	border := makeCase("border", [4]int{3, 2, 5, 3}, width)
	copy(border.Pixels[2*width+3:], []uint16{red, red, green, red, green})
	border.Pixels[3*width+3], border.Pixels[3*width+7] = red, red
	copy(border.Pixels[4*width+3:], []uint16{red, red, green, red, red})
	clear := makeCase("fill", [4]int{0, 0, width, height}, width+1)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x += 2 {
			clear.Pixels[y*clear.Stride+x], clear.Pixels[y*clear.Stride+x+1] = red, green
		}
	}
	half := makeCase("fill", [4]int{1, 1, 3, 2}, width)
	half.Alpha, half.AlphaByte = true, 96
	for y := 1; y < 3; y++ {
		copy(half.Pixels[y*width+1:], []uint16{0x5002, 0x1202, 0x5002})
	}
	cases := []primitiveCase{fill, border, clear, half}
	if path := os.Getenv("NOX_ORIGINAL_PACKED_PRIMITIVES"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		cases = nil
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE packed primitive fixture")
		}
	}

	r := NewRender(nil, nil)
	t.Cleanup(r.Part.Free)
	data := newRenderData(width, height)
	r.SetData(data)
	differences, checkedPixels := 0, 0
	for _, tc := range cases {
		frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*height), Stride: tc.Stride, Rect: image.Rect(0, 0, width, height)}
		seed(frame.Pix)
		r.SetPixBuffer(frame)
		clip := tc.Clip
		data.SetClip(tc.Clipping)
		data.SetImageClipBounds(image.Rect(clip[0], clip[1], clip[2], clip[3]))
		data.SetPrimitiveClipBounds(image.Rect(clip[0], clip[1], clip[2]-1, clip[3]-1))
		data.SetAlphaEnabled(tc.Alpha)
		data.SetAlpha(tc.AlphaByte)
		data.primitiveColor = primary
		data.SetColor2Packed(tc.Packed)
		x, y, w, h := tc.Geometry[0], tc.Geometry[1], tc.Geometry[2], tc.Geometry[3]
		switch tc.Kind {
		case "fill":
			r.DrawRectFilledOpaquePacked(x, y, w, h, data.Color2Packed())
		case "border":
			r.DrawBorderPacked(x, y, w, h, data.Color2Packed())
		case "line":
			r.drawLineHorizontalPacked(x, y, w, data.Color2Packed(), false)
		default:
			t.Fatalf("unknown GAME.EXE primitive %q", tc.Kind)
		}
		checkedPixels += len(frame.Pix)
		if !slices.Equal(frame.Pix, tc.Pixels) || data.primitiveColor != tc.Primary || data.secondaryPrimitiveColor != tc.Secondary ||
			data.IsAlphaEnabled() != tc.Alpha || data.Alpha() != tc.AlphaByte {
			differences++
			if differences <= 5 {
				t.Logf("%s %#08x at %v with pitch %d and clip %v: framebuffer or color state differs", tc.Kind, tc.Packed, tc.Geometry, tc.Stride, tc.Clip)
			}
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d packed primitives differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d packed primitives and %d pixel words", len(cases), checkedPixels)
}

func TestTypedLineAndPointPreserveTransparentPixelWord(t *testing.T) {
	const transparent = noxcolor.TransparentRGBA5551
	r := NewRender(nil, nil)
	t.Cleanup(r.Part.Free)
	r.SetData(newRenderData(8, 4))
	frame := noximage.NewImage16(image.Rect(0, 0, 8, 4))
	r.SetPixBuffer(frame)

	r.DrawLineFromPoints(transparent, image.Pt(1, 0), image.Pt(4, 0))
	r.DrawPoint(image.Pt(1, 1), 2, transparent)
	for _, point := range []image.Point{
		{X: 1, Y: 0}, {X: 2, Y: 0}, {X: 3, Y: 0}, {X: 4, Y: 0},
		{X: 1, Y: 1}, {X: 2, Y: 1}, {X: 1, Y: 2}, {X: 2, Y: 2},
	} {
		if got := frame.Pix[frame.PixOffset(point.X, point.Y)]; got != uint16(transparent) {
			t.Errorf("pixel at %v = %#04x, want %#04x", point, got, uint16(transparent))
		}
	}
}
