package server

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestMonsterActionFlee544760RejectsNaNSpeed(t *testing.T) {
	unit := fleeMonsterTestObject544760(t)
	unit.BaseMovementSpeed = float32(math.NaN())
	pops, moves := 0, 0
	monsterActionFlee544760(unit, monsterActionFleeHooks544760{
		frame: func() uint32 { return 1 }, tickRate: func() uint32 { return 30 },
		pop:                func() int { pops++; return 0 },
		followDetailedPath: func(*Object) bool { moves++; return false },
	})
	if pops != 1 || moves != 0 {
		t.Fatalf("NaN speed pop/move = %d/%d, want 1/0", pops, moves)
	}
}

func TestMonsterActionFlee544760PreservesOtherArguments(t *testing.T) {
	for _, count := range []int{-1, 0, 1, 2} {
		t.Run(string(rune('b'+count)), func(t *testing.T) {
			unit := fleeMonsterTestObject544760(t)
			update := unit.UpdateDataMonster()
			update.CurrentEnemy = &Object{WorldPosition: types.Ptf(120, 220)}
			head := update.AIStackHead()
			head.SetArgs(types.Ptf(300, 400), uint32(0xdeadbeef), uint32(0xaabbccdd))
			monsterActionFlee544760(unit, monsterActionFleeHooks544760{
				frame: func() uint32 { return 100 }, tickRate: func() uint32 { return 30 },
				pop: func() int { return 0 },
				generatePath: func(_ []types.Pointf, _ *Object, target *types.Pointf) int {
					if *target != update.CurrentEnemy.WorldPosition {
						t.Fatalf("target = %v", *target)
					}
					*target = types.Ptf(700, 800)
					return count
				},
			})
			want := unit.WorldPosition
			if count > 1 {
				want = types.Ptf(700, 800)
			}
			if head.ArgPos(0) != want || head.ArgU32(2) != 0xdeadbeef || head.ArgU32(3) != 0xaabbccdd {
				t.Fatalf("head args = %v/%#x/%#x, want %v/deadbeef/aabbccdd", head.ArgPos(0), head.ArgU32(2), head.ArgU32(3), want)
			}
		})
	}
}

func TestMonsterActionFlee544760RangeUsesUnspilledCoordinates(t *testing.T) {
	unit := fleeMonsterTestObject544760(t)
	unit.WorldPosition = types.Ptf(0, 0)
	update := unit.UpdateDataMonster()
	update.CurrentEnemy = &Object{WorldPosition: types.Ptf(math.Nextafter32(1, 0), 0.0003)}
	update.FleeRange, update.DetailedPathCount, update.DetailedPathFrame = 1, 3, 4
	monsterActionFlee544760(unit, monsterActionFleeHooks544760{
		frame: func() uint32 { return 20 }, tickRate: func() uint32 { return 30 },
		pop: func() int { return 0 },
	})
	if update.DetailedPathCount != 0 {
		t.Fatalf("rounded range retained stale path = %d", update.DetailedPathCount)
	}
}

func TestMonsterActionFlee544760RebuildsInsideOriginalRadius(t *testing.T) {
	for _, tc := range []struct {
		name      string
		x         float32
		pathAge   uint32
		wantBuild bool
	}{
		{"on radius", 0, 16, false},
		{"inside radius for half a second", 0x1p-48, 15, false},
		{"inside radius after half a second", 0x1p-48, 16, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			unit := fleeMonsterTestObject544760(t)
			unit.WorldPosition = types.Ptf(tc.x, 300)
			update := unit.UpdateDataMonster()
			update.CurrentEnemy = &Object{WorldPosition: types.Ptf(120, 300)}
			update.FleeRange = 120
			update.DetailedPathCount = 3
			update.DetailedPathFrame = 100 - tc.pathAge

			built := false
			monsterActionFlee544760(unit, monsterActionFleeHooks544760{
				frame:    func() uint32 { return 100 },
				tickRate: func() uint32 { return 30 },
				pop:      func() int { return 0 },
				generatePath: func(_ []types.Pointf, _ *Object, _ *types.Pointf) int {
					built = true
					return 2
				},
			})
			if built != tc.wantBuild {
				t.Fatalf("rebuilt path = %t, want %t", built, tc.wantBuild)
			}
		})
	}
}
