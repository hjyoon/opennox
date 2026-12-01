package server

import (
	"slices"
	"testing"

	"github.com/opennox/libs/types"
)

func TestObjectCircle517F90ExcludesBoundary(t *testing.T) {
	s := newDirectedVisionMap(t)
	center := types.Ptf(1000, 1000)
	inside := directedVisionUnit(types.Ptf(1149.99, 1200))
	boundary := directedVisionUnit(types.Ptf(1150, 1200))
	outside := directedVisionUnit(types.Ptf(1150.01, 1200))
	for _, obj := range []*Object{inside, boundary, outside} {
		s.Map.AddObjectToIndex(obj)
	}
	var visited []*Object
	s.Map.EachObjInCircle(center, 250, func(obj *Object) bool {
		visited = append(visited, obj)
		return true
	})
	if !slices.Equal(visited, []*Object{inside}) {
		t.Fatalf("visited %d objects, expected only the inside object", len(visited))
	}
}

func TestObjectCircle517F90UsesLiveCenterInsideCachedBounds(t *testing.T) {
	s := newDirectedVisionMap(t)
	center := types.Ptf(1000, 1000)
	first := directedVisionUnit(types.Ptf(1000, 900))
	later := directedVisionUnit(types.Ptf(1000, 1200))
	s.Map.AddObjectToIndex(first)
	s.Map.AddObjectToIndex(later)

	var visited []*Object
	s.Map.EachObjInCirclePtr517F90(&center, 250, func(obj *Object) bool {
		visited = append(visited, obj)
		center.Y = 900
		return true
	})
	if !slices.Equal(visited, []*Object{first}) {
		t.Fatalf("visited %d objects, expected only the first object", len(visited))
	}
}
