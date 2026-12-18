package server

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestPlayerCursorGeometry54AFB0CircleComparison(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	for _, tc := range []struct {
		name     string
		position types.Pointf
		cursor   types.Pointf
		radius   float32
		want     bool
	}{
		{"unordered cursor Y", types.Ptf(100, 100), types.Ptf(100, nan), 10, false},
		{"unordered cursor X below center", types.Ptf(100, 100), types.Ptf(nan, 81), 10, false},
		{"unordered cursor X above center", types.Ptf(100, 100), types.Ptf(nan, 79), 10, false},
		{"unordered projected Y", types.Ptf(100, nan), types.Ptf(100, 80), 10, false},
		{"unordered right edge on center line", types.Ptf(-inf, 100), types.Ptf(100, 80), inf, true},
		{"ordinary point inside", types.Ptf(100, 100), types.Ptf(106, 85), 10, true},
		{"ordinary point on circumference", types.Ptf(100, 100), types.Ptf(106, 88), 10, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidate := &Object{WorldPosition: tc.position, Elevation: 20}
			candidate.Shape.Kind = ShapeKindCircle
			candidate.Shape.Circle.Radius = tc.radius
			if got := PlayerCursorGeometry54AFB0(candidate, &tc.cursor, X87TruncateSignedDWORD419A70); got != tc.want {
				t.Errorf("cursor hit = %v, GAME.EXE = %v", got, tc.want)
			}
		})
	}
}
