package legacy

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestServerCursorWorldPositionOriginalRounding(t *testing.T) {
	player := &server.Player{CursorVec: image.Pt(16777219, -16777219)}
	if got, want := serverCursorWorldPosition_54AF57(player), types.Ptf(16777218, -16777218); got != want {
		t.Fatalf("cursor position = %v, GAME.EXE = %v", got, want)
	}
}

func TestFindServerObjectAtCursorOriginalHeightOrder(t *testing.T) {
	s := npcReflectLegacyServer4E17B0(t)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	if s.Walls.InitHigh() == 0 {
		t.Fatal("initialize wall grid")
	}
	t.Cleanup(s.Walls.Free)
	bestHeight := memmap.PtrFloat32(0x5D4594, serverCursorBestHeightOffset_834A64)
	polypType := memmap.PtrUint32(0x5D4594, serverCursorPolypTypeOffset_834A68)
	oldScan, oldHeight, oldPolypType := serverCursorScan, *bestHeight, *polypType
	t.Cleanup(func() { serverCursorScan, *bestHeight, *polypType = oldScan, oldHeight, oldPolypType })

	player := &server.Player{CursorVec: image.Pt(100, 100)}
	source := &server.Object{
		ObjClass:      object.ClassPlayer,
		WorldPosition: types.Ptf(80, 100),
		UpdateData:    unsafe.Pointer(&server.PlayerUpdateData{Player: player}),
	}
	first := &server.Object{
		ObjClass:      object.ClassMonster,
		ObjFlags:      object.FlagActive,
		WorldPosition: types.Ptf(100, 100),
		NextPosition:  types.Ptf(100, 100),
		Elevation:     3 * 0x1p-19,
	}
	first.Shape.Kind = server.ShapeKindCircle
	first.Shape.Circle.Radius = 10
	second := *first
	second.Elevation = 5 * 0x1p-20
	s.Map.AddObjectToIndex(&second)
	s.Map.AddObjectToIndex(first)

	// Both sums exceed 100, but GAME.EXE stores the first as exactly 100
	// before comparing the second. Nearest rounding leaves the first ahead.
	if got := FindServerObjectAtCursor_54AF40(source); got != &second {
		t.Errorf("fractional height winner = %p, GAME.EXE = %p", got, &second)
	}
	first.Elevation, second.Elevation = 0, 0
	if got := FindServerObjectAtCursor_54AF40(source); got != first {
		t.Errorf("exact height tie winner = %p, GAME.EXE = %p", got, first)
	}
}
