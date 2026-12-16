//go:build !server

package opennox

import (
	"image"
	"math"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/server"
)

func TestSelectionRingOriginalGeometry(t *testing.T) {
	const ringColor = noxcolor.RGBA5551(0x7c00)
	center := image.Pt(28, 20)
	for _, tc := range []struct {
		name        string
		worldOrigin image.Point
		position    image.Point
		box         bool
	}{
		{
			name:     "box sum just below 16",
			position: center, box: true,
		},
		{
			name:        "DWORD position wraps to screen center",
			worldOrigin: image.Pt(2147483620, 2147483628),
			position:    image.Pt(-2147483648, -2147483648),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pix := noximage.NewImage16(image.Rect(0, 0, 64, 48))
			render := noxrender.NewRender(nil, nil)
			t.Cleanup(render.Part.Free)
			render.SetPixBuffer(pix)
			data, free := noxrender.NewRenderData()
			t.Cleanup(free)
			data.SetClip(true)
			data.SetRenderBounds(pix.Rect)
			data.SetRenderClipRect_49F6F0(image.Point{}, pix.Rect.Size())
			render.SetData(data)
			c := &Client{r: &NoxRender{NoxRender: render}}
			target := &client.Drawable{WorldPosition: tc.position}
			if tc.box {
				target.Shape.Kind = server.ShapeKindBox
				target.Shape.Box.Width = math.Nextafter32(8, 0)
				target.Shape.Box.Height = 8
			} else {
				target.Shape.Kind = server.ShapeKindCircle
				target.Shape.Circle.Radius = 7.75
			}
			vp := &noxrender.Viewport{Screen: pix.Rect, World: image.Rectangle{Min: tc.worldOrigin}}
			c.drawSelectionRing_477470(vp, ringColor, target)

			for _, d := range []image.Point{{X: 13}, {X: -13}, {Y: 13}, {Y: -13}} {
				pos := center.Add(d)
				if got := pix.RGBA5551At(pos.X, pos.Y); got != ringColor {
					t.Errorf("stock opaque ring at %v = %#04x, want %#04x", pos, got.Color16(), ringColor.Color16())
				}
			}
			if got := pix.RGBA5551At(center.X+14, center.Y); got != 0x3400 {
				t.Errorf("stock alpha ring at max X = %#04x, want 0x3400", got.Color16())
			}
		})
	}
}
