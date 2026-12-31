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

func TestVisitObjectsAndMissiles517ED0KeepsFullTraversal(t *testing.T) {
	var m serverMap
	m.Init()
	t.Cleanup(m.Free)
	bounds := types.Rectf{Min: types.Ptf(320, 320), Max: types.Ptf(370, 360)}
	for _, x := range []float32{341, 352} {
		pos := types.Ptf(x, 340)
		indexRectProbe_517C10(&m, pos, 3)
		m.AddObjectToIndex(&Object{ObjClass: object.ClassMissile, ObjFlags: object.FlagActive, WorldPosition: pos, NextPosition: pos})
	}
	var all, stopped []*Object
	m.VisitObjectsAndMissilesInRect_517ED0(&bounds, func(obj *Object) {
		all = append(all, obj)
	})
	stop := func(obj *Object) bool {
		stopped = append(stopped, obj)
		return false
	}
	m.EachObjInRect(bounds, stop)
	m.EachMissileInRect(bounds, stop)
	if len(all) != 4 || !slices.Equal(stopped, []*Object{all[0], all[2]}) {
		t.Fatalf("full traversal %v, Go early exits %v", all, stopped)
	}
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

func TestVisitObjectsAndMissilesInRect517ED0ReadsBoundsAgainForMissiles(t *testing.T) {
	var m serverMap
	m.Init()
	t.Cleanup(m.Free)
	second := indexRectProbe_517C10(&m, types.Ptf(352, 340), 3)
	first := indexRectProbe_517C10(&m, types.Ptf(341, 340), 3)
	indexRectProbe_517C10(&m, types.Ptf(620, 340), 3)
	addMissile := func(pos types.Pointf) *Object {
		missile := &Object{ObjClass: object.ClassMissile, ObjFlags: object.FlagActive, WorldPosition: pos, NextPosition: pos}
		m.AddObjectToIndex(missile)
		return missile
	}
	nearMissile := addMissile(types.Ptf(345, 340))
	farMissile := addMissile(types.Ptf(621, 340))
	initial := types.Rectf{Min: types.Ptf(320, 320), Max: types.Ptf(370, 360)}
	updated := types.Rectf{Min: types.Ptf(590, 320), Max: types.Ptf(650, 360)}
	for _, moveBounds := range []bool{false, true} {
		bounds := initial
		var visited []*Object
		m.VisitObjectsAndMissilesInRect_517ED0(&bounds, func(candidate *Object) {
			visited = append(visited, candidate)
			if moveBounds && candidate == first {
				bounds = updated
			}
		})
		want := []*Object{first, second, nearMissile}
		if moveBounds {
			want = []*Object{first, farMissile}
		}
		if !slices.Equal(visited, want) {
			t.Fatalf("move bounds=%v: visited %v, want %v", moveBounds, visited, want)
		}
	}
}

func TestRectangleVisitorsSkipMissingCallback(t *testing.T) {
	var m serverMap
	m.Init()
	t.Cleanup(m.Free)
	m.VisitObjectsInRect_517C10(nil, nil)
	m.VisitObjectsAndMissilesInRect_517ED0(nil, nil)
	if m.rectQueryDepthIndex != -1 || m.rectQueryGenerations != [maxRectQueryDepth]uint32{} {
		t.Fatal("missing callback changed the rectangle query state")
	}
}
