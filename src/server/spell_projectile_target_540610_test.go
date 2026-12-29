package server

import (
	"math"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestSpellProjectileTarget540610MatchesOriginalDistance(t *testing.T) {
	center := types.Ptf(1000, 1000)
	for _, test := range []struct {
		name      string
		radius    float32
		positions []types.Pointf
		want      int
	}{
		{"radius spill includes target", 600, []types.Pointf{types.Ptf(425.8917541503906, 825.644775390625)}, 1},
		{"radius spill excludes target", 600, []types.Pointf{types.Ptf(849.8275756835938, 419.0970153808594)}, 0},
		{"nearest distance spill breaks early tie", 500, []types.Pointf{
			types.Ptf(581.91943359375, 725.758056640625), types.Ptf(1491.0433349609375, 905.78515625),
		}, 2},
		{"exact radius and tie", 100, []types.Pointf{types.Ptf(1000, 900), types.Ptf(1000, 1100)}, 1},
		{"unordered distance", 13, []types.Pointf{types.Ptf(float32(math.NaN()), 1000)}, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			world := newDirectedVisionMap(t)
			candidates := make([]*Object, 1, len(test.positions)+1)
			for _, position := range test.positions {
				indexedPosition := position
				if math.IsNaN(float64(position.X)) {
					indexedPosition.X = center.X
				}
				candidate := directedVisionUnit(indexedPosition)
				candidate.ObjClass = object.ClassMonsterGenerator
				world.Map.AddObjectToIndex(candidate)
				candidate.WorldPosition = position
				candidates = append(candidates, candidate)
			}
			got := world.FindSpellProjectileTarget_540610(&center, nil, 0, test.radius, 0, nil)
			if want := candidates[test.want]; got != want {
				t.Fatalf("selected %p, want original candidate %d (%p)", got, test.want, want)
			}
		})
	}
}

func TestSpellProjectileTarget540610ChopsSearchBounds(t *testing.T) {
	world := newDirectedVisionMap(t)
	center := types.Ptf(1000, 1000)
	// This point lies exactly at the maximum X of the original search bounds.
	candidate := directedVisionUnit(types.Ptf(math.Nextafter32(1100, 0), 1000))
	candidate.ObjClass = object.ClassMonsterGenerator
	candidate.Shape.Circle.Radius, candidate.Shape.Circle.RadiusSquared = 0, 0
	world.Map.AddObjectToIndex(candidate)
	if got := world.FindSpellProjectileTarget_540610(&center, nil, 0, 99.99999, 0, nil); got != nil {
		t.Fatalf("selected %p at the exclusive rectangle boundary", got)
	}
}
