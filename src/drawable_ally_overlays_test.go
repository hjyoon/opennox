package opennox

import (
	"image"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func TestOtherPlayerHealthBar4B8EB0SignedElevation(t *testing.T) {
	bounds := image.Rect(0, 0, 128, 128)
	render := noxrender.NewRender(nil, nil)
	data, free := noxrender.NewRenderDataHigh()
	defer free()
	render.SetData(data)
	data.SetClip(true)
	data.SetImageClipBounds(bounds)
	data.SetPrimitiveClipBounds(bounds)
	data.SetRenderBounds(bounds)
	front := &Client{r: &NoxRender{NoxRender: render}}
	redSlot := memmap.PtrUint32(0x85B3FC, legacy.DefaultRedColorOffset_85B7A8)
	oldRed, oldHighlight := *redSlot, legacy.ClientHighlightColor_853BAC()
	t.Cleanup(func() {
		*redSlot = oldRed
		legacy.SetClientHighlightColor_853BAC(oldHighlight)
	})
	red, highlight := noxcolor.RGB5551Color(255, 0, 0), noxcolor.RGB5551Color(32, 96, 40)
	*redSlot = red.Color32()
	legacy.SetClientHighlightColor_853BAC(highlight.Color32())
	vp := &noxrender.Viewport{Screen: bounds, World: bounds}
	for _, tc := range []struct {
		z        int16
		top      int
		poisoned bool
		fill     noxcolor.RGBA5551
	}{
		{5, 22, false, red},
		{-5, 32, true, highlight},
	} {
		dr := &client.Drawable{WorldPosition: image.Pt(60, 75), Elevation: uint16(tc.z)}
		dr.Shape.Circle.Radius = 5
		pix := noximage.NewImage16(bounds)
		render.SetPixBuffer(pix)
		front.drawOtherPlayerHealthBar_4B8EB0(vp, dr, 50, tc.poisoned)
		at := func(x, y int) uint16 { return pix.Pix[y*pix.Stride+x] }
		paint := uint16(tc.fill.Color32())
		if got := at(70, tc.top+24); got != paint {
			t.Errorf("z=%d, fill at (70,%d) = %04x, want %04x", tc.z, tc.top+24, got, paint)
		}
		if got := at(70, tc.top+23); got == paint {
			t.Errorf("z=%d, fill extended above its first row", tc.z)
		}
		if got := at(71, tc.top+47); got != paint {
			t.Errorf("z=%d, fill at (71,%d) = %04x, want %04x", tc.z, tc.top+47, got, paint)
		}
	}
}

func TestMonsterAllyMarker4BC428SignedElevation(t *testing.T) {
	viewport := &noxrender.Viewport{Screen: image.Rect(10, 20, 640, 480), World: image.Rect(100, 150, 730, 610)}
	for _, tc := range []struct {
		z    int16
		want image.Point
	}{
		{5, image.Pt(60, 72)},
		{-5, image.Pt(60, 82)},
	} {
		dr := &client.Drawable{WorldPosition: image.Pt(150, 225), ZSizeMax: 9.7, Elevation: uint16(tc.z)}
		if at := monsterAllyMarkerPosition_4BC428(viewport, dr); at != tc.want {
			t.Errorf("z=%d, marker = %v, want %v", tc.z, at, tc.want)
		}
	}
}
