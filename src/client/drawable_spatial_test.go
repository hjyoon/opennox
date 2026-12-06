package client

import (
	"image"
	"testing"
)

func TestNearestVisibleDrawableKeepsPE32Distances(t *testing.T) {
	var drawables clientDrawables
	drawables.initDrawableSpatialGrid_49A8E0()
	farther := &Drawable{WorldPosition: image.Pt(0, 0)}
	closer := &Drawable{WorldPosition: image.Pt(100, 0), NextInSpatialCell: farther}
	drawables.SpatialCells_7122AC[0][0] = closer

	for _, tc := range []struct {
		name      string
		x, radius int
		visible   func(*Drawable) bool
		want      *Drawable
	}{
		{name: "distance exceeds original search limit", x: 32768, radius: 33000},
		{name: "radius squared wraps to zero", radius: 65536},
		{name: "keep the smaller negative distance", x: 50000, radius: 65536, want: closer},
		{name: "equal distances keep the first drawable", x: 50, radius: 100, want: closer},
		{name: "distance equal to radius is excluded", radius: 100, visible: func(d *Drawable) bool { return d == closer }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			visible := tc.visible
			if visible == nil {
				visible = func(*Drawable) bool { return true }
			}
			if got := drawables.FindNearestVisibleDrawable_49ABF0(image.Pt(tc.x, 0), tc.radius, visible); got != tc.want {
				t.Fatalf("nearest drawable = %p, want %p", got, tc.want)
			}
		})
	}
}
