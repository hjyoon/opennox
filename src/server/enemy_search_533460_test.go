package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestFindVisibleEnemy5335D0KeepsOriginalRadiusBoundary(t *testing.T) {
	world := newDirectedVisionMap(t)
	guard := directedVisionUnit(types.Ptf(1000, 1000))
	guard.ObjClass, guard.TypeInd = object.ClassMonster, 20

	// GAME.EXE 005334B4 through 00533556 select this player. Rounding the
	// squared distance early makes the final score equal to the radius.
	player := directedVisionUnit(types.Ptf(1080.9009, 1058.778))
	player.TypeInd = 21
	player.UpdateData = unsafe.Pointer(&PlayerUpdateData{Player: new(Player)})
	world.Map.AddObjectToIndex(player)

	if got := world.FindVisibleEnemy_5335D0(guard, 100); got != player {
		t.Fatalf("selected %p, want player %p inside the original radius", got, player)
	}
}
