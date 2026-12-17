package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestAIPathReconstruction50C320UsesExecutableInset(t *testing.T) {
	if got := math.Float32bits(aiPathReconstructionInset50C320); got != 0x40133333 {
		t.Fatalf("AI path inset bits = %#x, want 0x40133333", got)
	}

	obj, update := monsterMoveSelectionFixture50D3B0(t)
	paths := &serverAIPaths{workingPathPoints_81AE94: make([]types.Pointf, 4)}
	end := &AIVisitNode{CellX: 10, CellY: 10}
	end.Parent = &AIVisitNode{CellX: 9, CellY: 11}

	paths.ReconstructPath_50C320(obj, end, nil)
	if got := paths.WorkingPathPoints_50CB10(); len(got) != 2 {
		t.Fatalf("reconstructed point count = %d, want 2", len(got))
	} else {
		wantBits := [][2]uint32{
			{0x4363b333, 0x437f4ccc},
			{0x43718000, 0x43718000},
		}
		for i, point := range got {
			bits := [2]uint32{math.Float32bits(point.X), math.Float32bits(point.Y)}
			if bits != wantBits[i] {
				t.Fatalf("reconstructed point %d bits = %#x, want %#x", i, bits, wantBits[i])
			}
		}
	}

	// From here the first path point is exactly eight units away in the
	// original. Both points are visible, so movement follows the second one.
	obj.WorldPosition = types.Ptf(math.Float32frombits(0x4363b333), math.Float32frombits(0x43774ccc))
	update.DetailedPathCount = uint32(paths.CopyDetailedSearchPath(update.DetailedPathPoints[:]))
	arrived := followMonsterDetailedPath_50D3B0(obj, func(types.Pointf, types.Pointf, MapTraceFlags) bool {
		return true
	})
	if arrived || update.DetailedPathCount != 2 || update.DetailedPathIndex != 1 {
		t.Fatalf("path follow arrived=%t count=%d selected=%d, want false, 2, 1", arrived, update.DetailedPathCount, update.DetailedPathIndex)
	}
}

func TestAIPathReconstruction50C320ConsumesDuplicateCellSlot(t *testing.T) {
	update := new(MonsterUpdateData)
	obj := &Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(update)}
	stale := types.Pointf{X: 123, Y: -456}
	paths := &serverAIPaths{workingPathPoints_81AE94: []types.Pointf{{}, stale, {}, {}}}
	end := &AIVisitNode{CellX: 10, CellY: 10}
	end.Parent = &AIVisitNode{CellX: 10, CellY: 10}

	paths.ReconstructPath_50C320(obj, end, nil)
	got := paths.WorkingPathPoints_50CB10()
	if len(got) != 2 {
		t.Fatalf("duplicate-cell point count = %d, want 2", len(got))
	}
	if got[0] != stale {
		t.Fatalf("duplicate-cell preserved slot = %v, want %v", got[0], stale)
	}
	wantEnd := types.Pointf{X: 241.5, Y: 241.5}
	if got[1] != wantEnd {
		t.Fatalf("duplicate-cell endpoint = %v, want %v", got[1], wantEnd)
	}
}
