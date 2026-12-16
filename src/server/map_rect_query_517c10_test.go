package server

import (
	"math"
	"slices"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func indexRectProbe_517C10(m *serverMap, pos types.Pointf, radius float32) *Object {
	obj := &Object{ObjClass: object.ClassObstacle, ObjFlags: object.FlagActive, WorldPosition: pos, NextPosition: pos}
	obj.Shape.Kind = ShapeKindCircle
	obj.Shape.Circle.Radius, obj.Shape.Circle.RadiusSquared = radius, radius*radius
	m.AddObjectToIndex(obj)
	return obj
}

func TestVisitObjectsInRect517C10UnorderedBounds(t *testing.T) {
	var m serverMap
	m.Init()
	t.Cleanup(m.Free)
	obj := indexRectProbe_517C10(&m, types.Ptf(333, 333), 8)
	rect := types.Rectf{Min: types.Ptf(320, 320), Max: types.Ptf(360, 360)}

	// GAME.EXE stamps the object before comparing its bounds. The two
	// lower comparisons let an unordered operand reach the next test.
	originalMin, originalMax := obj.CollisionBoundsMin, obj.CollisionBoundsMax
	bounds := []*float32{&obj.CollisionBoundsMin.X, &obj.CollisionBoundsMin.Y, &obj.CollisionBoundsMax.X, &obj.CollisionBoundsMax.Y}
	for i, bound := range bounds {
		obj.CollisionBoundsMin, obj.CollisionBoundsMax = originalMin, originalMax
		*bound = math.Float32frombits(0x7fc12001)
		calls := 0
		m.VisitObjectsInRect_517C10(&rect, func(*Object) { calls++ })
		wantCalls := 0
		if i < 2 {
			wantCalls = 1
		}
		if calls != wantCalls || obj.RectVisitGenerations != [2]uint32{uint32(i + 1), 0} {
			t.Errorf("bound %d: calls=%d want=%d, visit generations=%v", i, calls, wantCalls, obj.RectVisitGenerations)
		}
	}
}

func TestVisitObjectsInRect517C10ReadsLiveBoundsWithinInitialCells(t *testing.T) {
	for _, tc := range []struct {
		name       string
		initialMax float32
		wantFar    bool
	}{
		{"expansion reaches an object in a selected cell", 365, true},
		{"expansion leaves the initial cells in place", 339, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var m serverMap
			m.Init()
			t.Cleanup(m.Free)
			first := indexRectProbe_517C10(&m, types.Ptf(333, 333), 8)
			second := indexRectProbe_517C10(&m, types.Ptf(341, 340), 8)
			third := indexRectProbe_517C10(&m, types.Ptf(347, 346), 10)
			far := indexRectProbe_517C10(&m, types.Ptf(423, 335), 4)

			rect := types.Rectf{Min: types.Ptf(320, 320), Max: types.Ptf(tc.initialMax, 360)}
			var visits []types.Pointf
			m.VisitObjectsInRect_517C10(&rect, func(obj *Object) {
				visits = append(visits, obj.Pos())
				rect.Max.X = 500
			})
			want := []types.Pointf{third.Pos(), second.Pos(), first.Pos()}
			var wantFarGeneration uint32
			if tc.wantFar {
				want = append(want, far.Pos())
				wantFarGeneration = 1
			}
			if !slices.Equal(visits, want) || far.RectVisitGenerations[0] != wantFarGeneration {
				t.Fatalf("visits=%v want=%v, far generation=%d want=%d", visits, want, far.RectVisitGenerations[0], wantFarGeneration)
			}
		})
	}
}
