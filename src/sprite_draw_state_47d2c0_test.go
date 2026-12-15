//go:build !server

package opennox

import (
	"encoding/binary"
	"image"
	"slices"
	"testing"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func TestSpriteDrawState47D2C0SignedPositionAndPixels(t *testing.T) {
	const renderBase = 0x973F18
	core := noxrender.NewRender(nil, nil)
	t.Cleanup(core.Part.Free)
	data, free := noxrender.NewRenderDataHigh()
	t.Cleanup(free)
	core.SetData(data)
	pix := noximage.NewImage16(image.Rect(0, 0, 8, 8))
	core.SetPixBuffer(pix)
	data.SetClip(true)
	data.SetImageClipBounds(pix.Rect)
	r := NewNoxRender(core)
	previousClient := noxClient
	state := memmap.Slice(renderBase, 0)[:0x80]
	previousState := slices.Clone(state)
	previousClipping := legacy.HorizontalSpriteClipPending_973F30()
	t.Cleanup(func() {
		noxClient = previousClient
		copy(state, previousState)
		legacy.SetHorizontalSpriteClipPending_973F30(int(previousClipping))
	})
	noxClient = &Client{Client: &client.Client{GUI: &gui.GUI{}}, r: r}
	legacy.SetHorizontalSpriteClipPending_973F30(0)
	*memmap.PtrUint32(renderBase, 0x973F5C-renderBase) = 1
	const color = 0x23AD
	encoded := make([]byte, 17+3*3*2)
	binary.LittleEndian.PutUint32(encoded, 3)
	binary.LittleEndian.PutUint32(encoded[4:], 3)
	for offset := 17; offset < len(encoded); offset += 2 {
		binary.LittleEndian.PutUint16(encoded[offset:], color)
	}

	for _, pos := range []image.Point{{X: -1, Y: 2}, {X: 2, Y: -1}, {X: -1, Y: -1}, {X: 2, Y: 2}, {X: 32768, Y: 2}, {X: -32768, Y: 2}} {
		img := noxrender.NewRawImage(2, encoded)
		clear(pix.Pix)
		*memmap.PtrUint32(renderBase, 0x973F90-renderBase) = 1
		noxClient.GUI.ViewportMarginsDirty_973F78 = 0
		r.DrawImageAt(img, pos)
		if noxClient.GUI.ViewportMarginsDirty_973F78 != 1 || img.LastDrawnX != uint16(pos.X) || img.LastDrawnY != uint16(pos.Y) {
			t.Fatalf("first draw at %v did not record the new position", pos)
		}
		if memmap.Uint32(renderBase, 0x973F90-renderBase) != 0 {
			t.Fatal("drawing left the one-shot parameter flag set")
		}

		firstPixels := slices.Clone(pix.Pix)
		clear(pix.Pix)
		noxClient.GUI.ViewportMarginsDirty_973F78 = 0
		r.DrawImageAt(img, pos)
		// A full-width coordinate beyond the signed WORD range changes on every draw.
		wantDirty := bool2int(pos.X != int(int16(pos.X)) || pos.Y != int(int16(pos.Y)))
		if got := noxClient.GUI.ViewportMarginsDirty_973F78; int(got) != wantDirty {
			t.Fatalf("second draw at %v marked margins %d, want %d", pos, got, wantDirty)
		}
		if !slices.Equal(pix.Pix, firstPixels) {
			t.Fatalf("second draw at %v did not reproduce the same pixels", pos)
		}
		ink := image.Rectangle{Min: pos, Max: pos.Add(image.Pt(3, 3))}.Intersect(pix.Rect)
		for y := range pix.Rect.Dy() {
			for x := range pix.Rect.Dx() {
				want := uint16(0)
				if image.Pt(x, y).In(ink) {
					want = color
					// The original raw decoder skips three bytes per clipped top row.
					if 3*(ink.Min.Y-pos.Y)&1 != 0 {
						want = color>>8 | (color&0xff)<<8
					}
				}
				if got := pix.Pix[pix.PixOffset(x, y)]; got != want {
					t.Fatalf("sprite at %v, pixel (%d, %d) = %#x, want %#x", pos, x, y, got, want)
				}
			}
		}
	}

	words := [...]uintptr{0x973F44, 0x973F80, 0x973F20, 0x973F3C, 0x973F38, 0x973F7C, 0x973F2C, 0x973F90}
	for _, address := range words {
		*memmap.PtrUint32(renderBase, address-renderBase) = 0xA5A5A5A5
	}
	resetSpriteRenderState_47D200()
	for _, address := range words {
		if got := memmap.Uint32(renderBase, address-renderBase); got != 0 {
			t.Fatalf("render reset left %#x at PE32 %#x", got, address)
		}
	}
}
