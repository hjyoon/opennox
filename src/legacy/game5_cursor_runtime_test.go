package legacy

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestServerCursorWorldPositionOriginalRounding(t *testing.T) {
	player := &server.Player{CursorVec: image.Pt(16777219, -16777219)}
	if got, want := serverCursorWorldPosition_54AF57(player), types.Ptf(16777218, -16777218); got != want {
		t.Fatalf("cursor position = %v, GAME.EXE = %v", got, want)
	}
}

func serverCursorTestWorld(t *testing.T) *server.Server {
	t.Helper()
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
	return s
}

func TestFindServerObjectAtCursorOriginalHeightOrder(t *testing.T) {
	s := serverCursorTestWorld(t)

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

func TestFindServerObjectAtCursorRefreshesPlayerSlotBeforeObserverFilter(t *testing.T) {
	s := serverCursorTestWorld(t)
	oldLocalCode := ClientPlayerNetCode()
	t.Cleanup(func() { ClientSetPlayerNetCode(oldLocalCode) })
	const (
		targetCode = 0x1235
		unsetIndex = 199
	)
	source := &server.Object{
		ObjClass:      object.ClassPlayer,
		WorldPosition: types.Ptf(80, 100),
		UpdateData: unsafe.Pointer(&server.PlayerUpdateData{
			Player: &server.Player{CursorVec: image.Pt(100, 100)},
		}),
	}
	target := &server.Object{
		ObjClass: object.ClassPlayer, ObjFlags: object.FlagActive, NetCode: targetCode,
		WorldPosition: types.Ptf(100, 100), NextPosition: types.Ptf(100, 100),
	}
	target.Shape.Kind = server.ShapeKindCircle
	target.Shape.SetCircleRadius(10)
	s.Map.AddObjectToIndex(target)

	first := s.Players.ByIndRaw(7)
	second := s.Players.ByIndRaw(21)
	first.Active, second.Active = 1, 1
	first.NetCodeVal, second.NetCodeVal = targetCode, targetCode
	for _, tc := range []struct {
		name     string
		observer bool
		headless bool
		wantHit  bool
		wantSlot int
	}{
		{"first active slot", false, false, true, 7},
		{"excluded observer still refreshes its slot", true, false, false, 7},
		{"headless local target skips lookup", false, true, false, unsetIndex},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first.PlayerInd, second.PlayerInd = unsetIndex, unsetIndex
			first.StatusFlags = 0
			if tc.observer {
				first.StatusFlags = server.PlayerStatusObserver
			}
			ClientSetPlayerNetCode(targetCode)
			if tc.headless {
				noxflags.SetEngine(noxflags.EngineNoRendering)
				t.Cleanup(func() { noxflags.UnsetEngine(noxflags.EngineNoRendering) })
			}
			if got := FindServerObjectAtCursor_54AF40(source); (got == target) != tc.wantHit {
				t.Errorf("cursor target = %p, want hit on %p = %v", got, target, tc.wantHit)
			}
			if first.Index() != tc.wantSlot || second.Index() != unsetIndex {
				t.Errorf("player slot indices = %d/%d, want %d/%d", first.Index(), second.Index(), tc.wantSlot, unsetIndex)
			}
		})
	}
}
