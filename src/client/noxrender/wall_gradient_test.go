package noxrender

import (
	"encoding/binary"
	"image"
	"slices"
	"testing"

	"github.com/opennox/libs/noximage"
)

func TestWallSpanPixelsMatchGAMEEXE_480700(t *testing.T) {
	// Original RGB555 pixels in a wall span lit by ColorLight.
	want := [...]uint16{0xc6, 0x112, 0x567, 0x9b3, 0xde9, 0xe54, 0x128a, 0x16c0, 0x140b, 0x1841, 0x188c, 0xdead}
	// Type-3 records start after a 17-byte header, so their RGB555 data
	// can begin at an odd offset.
	var source [1 + 2*(len(want)-1)]byte
	for i := range len(want) - 1 {
		pixel := uint16((i&31)<<10 | ((3*i+8)&31)<<5 | (17*i+9)&31)
		binary.LittleEndian.PutUint16(source[1+2*i:], pixel)
	}
	light := [3]uint32{52736, 53504, 48640}
	var lightStep [3]uint32
	for i, step := range [...]int32{-713, -343, -675} {
		lightStep[i] = uint32(step)
	}
	var got [len(want)]uint16
	got[len(got)-1] = 0xdead
	shadeWallSpan_480700(got[:len(got)-1], source[1:], light, lightStep)
	if got != want {
		t.Fatalf("shaded span = %04x, want %04x", got, want)
	}
}

func TestGradientWallInterlacingCopiesEntireTransparentTail_481365(t *testing.T) {
	encoded := make([]byte, imagePixelHeaderSize)
	binary.LittleEndian.PutUint32(encoded[0:4], 6)
	binary.LittleEndian.PutUint32(encoded[4:8], 2)
	encoded = append(encoded, 2, 3, 0xff, 0x7f, 0xff, 0x7f, 0xff, 0x7f, 1, 3, 1, 6)
	frame := noximage.NewImage16(image.Rect(0, 0, 8, 2))
	for i := range frame.Pix {
		frame.Pix[i] = uint16(i + 1)
	}
	light := [3]uint32{255, 255, 255}
	DrawGradientWallSprite_480EF0(frame, encoded, image.Pt(1, 0), &light, &light, WallGradientOptions{
		Viewport: frame.Rect, RightClipX: 5, BottomClipY: 2, BackbufferHeight: 2,
	})

	// The original copies all six pixels, including the transparent run
	// that extends two pixels past the sight clip at screen X=5.
	want := []uint16{9, 0x7bde, 0x7bde, 0x7bde, 5, 6, 7, 16}
	if got := frame.Row(1); !slices.Equal(got, want) {
		t.Fatalf("interlaced row = %04x, want %04x", got, want)
	}
}

func TestGradientWallContinuesAfterZeroWidthRuns_4812C2(t *testing.T) {
	encoded := make([]byte, imagePixelHeaderSize)
	binary.LittleEndian.PutUint32(encoded[0:4], 4)
	binary.LittleEndian.PutUint32(encoded[4:8], 2)
	encoded = append(encoded,
		1, 0, 1, 4, // The row above the viewport.
		1, 0, 2, 0, 1, 1, 2, 3, 0xff, 0x7f, 0xff, 0x7f, 0xff, 0x7f,
	)
	frame := noximage.NewImage16(image.Rect(0, 0, 8, 2))
	for i := range frame.Pix {
		frame.Pix[i] = 0xa000 + uint16(i)
	}
	light := [3]uint32{255, 255, 255}
	DrawGradientWallSprite_480EF0(frame, encoded, image.Pt(2, -1), &light, &light, WallGradientOptions{
		Viewport: frame.Rect, RightClipX: 8, BottomClipY: 2, BackbufferHeight: 2, HighResolution: true,
	})

	// Preserve the transparent pixel at x=2. The original MMX span
	// writes a stray pixel there if called for the empty packed run.
	want := []uint16{0xa000, 0xa001, 0xa002, 0x7bde, 0x7bde, 0x7bde, 0xa006, 0xa007}
	if got := frame.Row(0); !slices.Equal(got, want) {
		t.Fatalf("clipped row = %04x, want %04x", got, want)
	}
}
