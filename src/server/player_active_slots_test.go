package server

import (
	"testing"

	"github.com/opennox/libs/common"
)

func TestActivePlayerSlotsUseFullPE32Word(t *testing.T) {
	players := serverPlayers{list: make([]Player, common.MaxPlayers)}
	first, second, last := &players.list[1], &players.list[7], &players.list[31]
	first.PlayerInd = 1
	first.activeWordUpperBytes = [3]byte{1, 0, 0}
	second.PlayerInd = 7
	second.activeWordUpperBytes = [3]byte{0, 0, 0x80}
	second.PlayerUnit = &Object{}
	last.PlayerInd = 31
	last.Active = 1
	last.PlayerUnit = &Object{}
	players.list[0].PlayerUnit = &Object{}

	if got := players.First(); got != first {
		t.Fatalf("first active slot = %p, want slot 1 (%p)", got, first)
	}
	if got := players.Next(first); got != second {
		t.Fatalf("next active slot = %p, want slot 7 (%p)", got, second)
	}
	if players.Next(second) != last || players.Next(last) != nil || players.Next(nil) != nil {
		t.Fatal("active slot iteration did not advance to slot 31 and stop")
	}
	if got := players.Count(); got != 3 {
		t.Fatalf("active slot count = %d, want 3", got)
	}
	if players.FirstUnit() != second.PlayerUnit {
		t.Fatal("unit iteration must skip inactive records and active records without units")
	}

	// GAME.EXE uses the slot byte in the input record to resume iteration.
	first.PlayerInd = 7
	if players.Next(first) != last {
		t.Fatal("iteration did not resume from the stored slot")
	}
	if players.ByInd(1) != first || first.PlayerInd != 1 {
		t.Fatal("indexed lookup did not restore the slot byte")
	}

	second.ClearActiveSlot_4DE85E()
	if players.Next(first) != last || players.Count() != 2 || players.ByInd(7) != nil {
		t.Fatal("clearing an active word did not remove its slot from the roster")
	}
}
