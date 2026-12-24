package opennox

import (
	"image"
	"math"
	"testing"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestViewportProjectionKeepsOriginalDWORDs(t *testing.T) {
	previousOffset := viewportWorldOffset_6E0080
	t.Cleanup(func() { viewportWorldOffset_6E0080 = previousOffset })

	// Captured from GAME.EXE 00475933 and the five coordinate transforms.
	for _, c := range []struct {
		name                          string
		screen, world, input          image.Point
		origin, wantScreen, wantWorld image.Point
	}{
		{
			name:       "origin wraps",
			screen:     image.Pt(math.MinInt32, math.MinInt32),
			input:      image.Pt(1, -1),
			origin:     image.Pt(math.MinInt32, math.MinInt32),
			wantScreen: image.Pt(math.MinInt32+1, math.MaxInt32),
			wantWorld:  image.Pt(math.MinInt32+1, math.MaxInt32),
		},
		{
			name:       "coordinates wrap with an in-range origin",
			screen:     image.Pt(-1, 1),
			world:      image.Pt(math.MinInt32+1, math.MinInt32+1),
			input:      image.Pt(math.MinInt32+1, math.MaxInt32),
			origin:     image.Pt(math.MinInt32+2, math.MinInt32),
			wantScreen: image.Pt(-1, -1),
			wantWorld:  image.Pt(3, -1),
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			vp := noxrender.Viewport{Screen: image.Rectangle{Min: c.screen}, World: image.Rectangle{Min: c.world}}
			viewportWorldOffset_6E0080 = vp.ToWorldPos(image.Point{})
			for _, check := range []struct {
				name      string
				got, want image.Point
			}{
				{"published origin", viewportWorldOffset_6E0080, c.origin},
				{"viewport to screen", vp.ToScreenPos(c.input), c.wantScreen},
				{"viewport to world", vp.ToWorldPos(c.input), c.wantWorld},
				{"shared to screen", viewportWorldToScreen_4739A0(c.input), c.wantScreen},
				{"shared to world", viewportScreenToWorld_473970(c.input), c.wantWorld},
				{"shared screen Y", image.Pt(0, viewportWorldToScreenY_4739D0(c.input.Y)), image.Pt(0, c.wantScreen.Y)},
			} {
				if check.got != check.want {
					t.Errorf("%s: got %v, want %v", check.name, check.got, check.want)
				}
			}
		})
	}
}
