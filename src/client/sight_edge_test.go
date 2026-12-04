package client

import (
	"image"
	"log/slog"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestSightSoftEdgeAcrossDirections(t *testing.T) {
	// GAME.EXE 498B50 steps by one signed pixel on the minor axis.
	cases := []struct {
		name        string
		delta, step image.Point
	}{
		{"right", image.Pt(20, 0), image.Pt(0, 1)},
		{"down-right-shallow", image.Pt(20, 7), image.Pt(0, 1)},
		{"down-right-diagonal", image.Pt(20, 20), image.Pt(-1, 0)},
		{"down-right-steep", image.Pt(7, 20), image.Pt(-1, 0)},
		{"down", image.Pt(0, 20), image.Pt(-1, 0)},
		{"down-left-steep", image.Pt(-7, 20), image.Pt(-1, 0)},
		{"down-left-diagonal", image.Pt(-20, 20), image.Pt(-1, 0)},
		{"down-left-shallow", image.Pt(-20, 7), image.Pt(0, -1)},
		{"left", image.Pt(-20, 0), image.Pt(0, -1)},
		{"up-left-shallow", image.Pt(-20, -7), image.Pt(0, -1)},
		{"up-left-diagonal", image.Pt(-20, -20), image.Pt(1, 0)},
		{"up-left-steep", image.Pt(-7, -20), image.Pt(1, 0)},
		{"up", image.Pt(0, -20), image.Pt(1, 0)},
		{"up-right-steep", image.Pt(7, -20), image.Pt(1, 0)},
		{"up-right-diagonal", image.Pt(20, -20), image.Pt(1, 0)},
		{"up-right-shallow", image.Pt(20, -7), image.Pt(0, 1)},
	}

	bounds := image.Rect(0, 0, 64, 64)
	origin := image.Pt(32, 32)
	white := noxcolor.RGB5551Color(255, 255, 255)
	black := noxcolor.RGB5551Color(0, 0, 0)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := noxrender.NewRender(slog.Default(), nil)
			data, free := noxrender.NewRenderData()
			defer free()
			data.SetClip(true)
			data.SetPrimitiveClipBounds(image.Rect(0, 0, 63, 63))
			r.SetData(data)

			got, want := noximage.NewImage16(bounds), noximage.NewImage16(bounds)
			for i := range got.Pix {
				got.Pix[i], want.Pix[i] = uint16(white), uint16(white)
			}
			r.SetPixBuffer(got)
			client := &Client{r: r}
			client.Sight.addSightPoint(origin, 0, sightKindSoftEdge)
			client.Sight.addSightPoint(origin.Add(tc.delta), 0, sightKindWall)
			client.DrawSightEdges_498AE0()

			r.SetPixBuffer(want)
			data.SetAlphaEnabled(true)
			for i := 0; i < 10; i++ {
				data.SetAlpha(byte(208 - i*20))
				r.DrawVector(origin.Add(tc.step.Mul(i)), tc.delta, black)
			}
			for i, pixel := range got.Pix {
				if pixel != want.Pix[i] {
					t.Fatalf("boundary pixel (%d, %d) = %#04x, want %#04x", i%got.Stride, i/got.Stride, pixel, want.Pix[i])
				}
			}
		})
	}
}
