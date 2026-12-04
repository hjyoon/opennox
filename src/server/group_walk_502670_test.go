package server

import (
	"image"
	"math"
	"reflect"
	"testing"
	"unsafe"
)

func TestForEachGroup502670NativeObjectsAndHighIDs(t *testing.T) {
	groupID := uint32(0xf1234567)
	const extent = uint32(0xe1234567)
	s := &Server{}
	obj := &Object{Extent: extent}
	s.Objs.List = obj
	child := &MapGroup{kind: byte(MapGroupObjects), GroupIndex: groupID, Items: &MapGroupItem{IndexOrWallXWord: extent, NextItem: &MapGroupItem{IndexOrWallXWord: extent + 1}}}
	root := &MapGroup{kind: byte(MapGroupGroups), Items: &MapGroupItem{IndexOrWallXWord: groupID}}
	s.MapGroups.RegisterMapGroup_57C3B0(child)
	if got := s.MapGroups.GroupByIndex_57C0A0(int(int32(groupID))); got != child {
		t.Fatalf("signed ABI32 group ID resolved to %p, want %p", got, child)
	}
	var got []any
	s.ForEachGroup502670(root, MapGroupObjects, func(v any) { got = append(got, v) })
	if len(got) != 1 || got[0] != obj {
		t.Fatalf("object visits = %v, want exact pointer %p", got, obj)
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(obj)) <= math.MaxUint32 {
		t.Fatalf("object pointer = %p, want native address above 4 GiB", obj)
	}
}

func TestForEachGroup502670NativeWaypointAndWall(t *testing.T) {
	s := &Server{}
	wp := &Waypoint{Index: 0xfedcba98}
	s.WPs.List = wp
	wpGroup := &MapGroup{kind: byte(MapGroupWaypoints), Items: &MapGroupItem{IndexOrWallXWord: wp.Index}}
	var got []any
	s.ForEachGroup502670(wpGroup, MapGroupWaypoints, func(v any) { got = append(got, v) })
	if !reflect.DeepEqual(got, []any{wp}) {
		t.Fatalf("waypoint visits = %v, want exact pointer %p", got, wp)
	}

	s.Walls.byPos = make([]*Wall, 1<<13)
	wall1 := &Wall{GridX: 2, GridY: 4}
	wall2 := &Wall{GridX: 8, GridY: 4}
	for _, w := range []*Wall{wall1, wall2} {
		ind, ok := wallArrayInd(w.GridPos())
		if !ok {
			t.Fatalf("invalid wall grid position: %v", w.GridPos())
		}
		s.Walls.byPos[ind] = w
	}
	child := &MapGroup{kind: byte(MapGroupWalls), GroupIndex: 2, Items: &MapGroupItem{IndexOrWallXWord: 8, WallYWord: 4}}
	s.MapGroups.RegisterMapGroup_57C3B0(child)
	wallGroup := &MapGroup{kind: byte(MapGroupWalls), Items: &MapGroupItem{IndexOrWallXWord: 2, WallYWord: 4}}
	got = nil
	s.ForEachGroup502670(wallGroup, MapGroupWalls, func(v any) { got = append(got, v) })
	if !reflect.DeepEqual(got, []any{wall1, wall2}) {
		t.Fatalf("wall visits and original fallthrough = %v, want [%p %p]", got, wall1, wall2)
	}
	if s.Walls.GetWallAtGrid(image.Pt(2, 4)) != wall1 {
		t.Fatal("wall fixture did not resolve through the normal server index")
	}
}
