package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func TestForwardEnemySearch5333F0(t *testing.T) {
	t.Cleanup(noxflags.BindGameFlagState(new(noxflags.GameFlagState), nil))
	for _, test := range []struct {
		dx, dy        float32
		quest, inCone bool
	}{
		{100, 0, false, true}, {-100, 0, false, false}, {0, 100, false, false},
		{50, 86.60254, false, false}, {50, 86.6, false, true},
		{300, 0, false, false}, {300, 0, true, true},
	} {
		noxflags.ResetGame()
		if test.quest {
			noxflags.SetGame(noxflags.GameModeQuest)
		}
		world := newDirectedVisionMap(t)
		guard := directedVisionUnit(types.Ptf(1000, 1000))
		guard.ObjClass, guard.TypeInd = object.ClassMonster, 20
		player := directedVisionUnit(types.Ptf(1000+test.dx, 1000+test.dy))
		player.TypeInd = 21
		player.UpdateData = unsafe.Pointer(&PlayerUpdateData{Player: new(Player)})
		world.Map.AddObjectToIndex(player)
		if got := world.findVisibleEnemyInForwardCone_5333F0(guard); (got == player) != test.inCone {
			t.Errorf("forward search %+v found=%v", test, got == player)
		}
		if test.dx < 0 && (world.FindPixieTarget_533570(guard) != player || world.FindVisibleEnemy_5335D0(guard, 250) != player) {
			t.Fatal("forward query changed subsequent unrestricted queries")
		}
	}
	if insideEnemySearchCone(0, 1, 0, 2) || insideEnemySearchCone(0, math.NaN(), 0, 1) {
		t.Fatal("equal and unordered comparisons must fail")
	}
}

func TestMonsterLabels534490(t *testing.T) {
	for label, value := range map[string]float32{"HOSTILE": 0.83, "NORMAL": 0.5, "PASSIVE": 0.16, "LOBOTOMIZED": 0} {
		if monsterAggressionLabel_534490(value) != label || parseMonsterAggressionLabel_5344C0(label+"\x00junk") != value {
			t.Errorf("aggression %q", label)
		}
	}
	for i, label := range []string{"INTERRUPT", "DEFENSE", "HARASSMENT", "OFFENSE", "RETREAT"} {
		if monsterTacticLabel_534530(int32(i)) != label || parseMonsterTacticLabel_534550(label+"\x00junk") != int32(i) {
			t.Errorf("tactic %q", label)
		}
	}
	if monsterAggressionLabel_534490(1) != "HOSTILE" || monsterAggressionLabel_534490(float32(math.NaN())) != "HOSTILE" ||
		parseMonsterAggressionLabel_5344C0("passive") != 0.5 || monsterTacticLabel_534530(-1) != "INTERRUPT" ||
		monsterTacticLabel_534530(5) != "INTERRUPT" || parseMonsterTacticLabel_534550("defense") != 3 {
		t.Fatal("incorrect label fallback")
	}
}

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
