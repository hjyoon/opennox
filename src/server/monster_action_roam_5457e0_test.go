package server

import (
	"fmt"
	"math"
	"reflect"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

func newMonsterRoamTest5457E0(t *testing.T) (*Object, monsterActionRoamHooks5457E0) {
	t.Helper()
	unit := monsterActionTestObject50A910(t)
	unit.WorldPosition = types.Ptf(300, 300)
	update := unit.UpdateDataMonster()
	update.AIStack[0] = AIStackItem{Action: uint32(ai.ACTION_ROAM), Args: [4]uintptr{0, 0, 1, 0}}
	return unit, monsterActionRoamHooks5457E0{
		frame:              func() uint32 { return 100 },
		tickRate:           func() uint32 { return 30 },
		random:             func(minimum, _ int) int { return minimum },
		noticeThreat:       func() int { return 0 },
		interestingSound:   func() int { return 0 },
		nearestWaypoint:    func(types.Pointf, byte) *Waypoint { return nil },
		fallbackWaypoint:   func(*Object, *types.Pointf) *Waypoint { return nil },
		setDetailedPath:    func(*Object, *types.Pointf) {},
		followDetailedPath: func(*Object) bool { return false },
		moveAudio:          func(*Object) {},
		push:               func(action ai.ActionType, _ ...any) *AIStackItem { return &AIStackItem{Action: uint32(action)} },
		pop:                func() int { return 0 },
	}
}

func TestMonsterRoam5457E0UsesOriginalWaypointDistance(t *testing.T) {
	for _, tc := range []struct {
		name    string
		point   types.Pointf
		arrived bool
	}{
		{"on the boundary", types.Ptf(308, 300), true},
		{"outside by a fractional tile", types.Ptf(308, 300.001), false},
		{"unordered component", types.Ptf(308, float32(math.NaN())), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			unit, hooks := newMonsterRoamTest5457E0(t)
			following := &Waypoint{WorldPosition: types.Ptf(340, 330), LinkFlags: 1, Flags: WaypointFlagEnabled}
			current := &Waypoint{WorldPosition: tc.point, LinkFlags: 1, Flags: WaypointFlagEnabled, LinkCount: 1}
			current.Links[0] = WaypointSub{Waypoint: following, LinkFlags: 1}
			unit.UpdateDataMonster().AIStackHead().Args[0] = uintptr(unsafe.Pointer(current))
			var target *types.Pointf
			hooks.setDetailedPath = func(_ *Object, pos *types.Pointf) { target = pos }
			monsterActionRoam5457E0(unit, hooks)
			want := &current.WorldPosition
			if tc.arrived {
				want = &following.WorldPosition
			}
			if target != want {
				t.Fatalf("selected path target %v, want %v", target, want)
			}
			runtime.KeepAlive(current)
			runtime.KeepAlive(following)
		})
	}
}

func TestMonsterRoam5457E0WaitDrawsOnlyAfterSuccessfulPush(t *testing.T) {
	for _, name := range []string{"missing waypoint", "invisible bot"} {
		for _, succeeds := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/push succeeds=%t", name, succeeds), func(t *testing.T) {
				unit, hooks := newMonsterRoamTest5457E0(t)
				frame, tickRate := uint32(96), uint32(30)
				hooks.frame = func() uint32 { return frame }
				hooks.tickRate = func() uint32 { return tickRate }
				searchedFallback := false
				hooks.nearestWaypoint = func(types.Pointf, byte) *Waypoint {
					unit.UpdateDataMonster().AIStackHead().Args[2] = 0x80
					return nil
				}
				hooks.fallbackWaypoint = func(*Object, *types.Pointf) *Waypoint {
					searchedFallback = true
					return nil
				}

				var draws, wantDraws [][2]int
				wantDeadline := uint32(158)
				if name == "invisible bot" {
					unit.UpdateDataMonster().StatusFlags = object.MonStatusBot
					unit.Buffs = 1 << ENCHANT_INVISIBLE
					wantDraws = append(wantDraws, [2]int{0, 100})
					wantDeadline = 224
					if succeeds {
						wantDraws = append(wantDraws, [2]int{3, 10})
					}
				} else if succeeds {
					wantDraws = append(wantDraws, [2]int{30, 60})
				}
				hooks.random = func(lo, hi int) int {
					draws = append(draws, [2]int{lo, hi})
					if lo == 0 && hi == 100 {
						return 5
					}
					frame, tickRate = 128, 32
					return lo
				}
				var wait *AIStackItem
				hooks.push = func(action ai.ActionType, _ ...any) *AIStackItem {
					if action == ai.ACTION_WAIT && !succeeds {
						return nil
					}
					item := &AIStackItem{Action: uint32(action)}
					if action == ai.ACTION_WAIT {
						wait = item
					}
					return item
				}
				monsterActionRoam5457E0(unit, hooks)
				if !reflect.DeepEqual(draws, wantDraws) {
					t.Errorf("RNG draws = %v, want %v", draws, wantDraws)
				}
				if succeeds && (wait == nil || wait.ArgU32(0) != wantDeadline) {
					t.Errorf("wait = %+v, want deadline %d", wait, wantDeadline)
				}
				if searchedFallback != (name == "missing waypoint") {
					t.Errorf("searched fallback = %t, want fallback for the live waypoint mask", searchedFallback)
				}
			})
		}
	}
}

func TestMonsterRoam5457E0ReadsWaypointSlotAfterHearing(t *testing.T) {
	unit, hooks := newMonsterRoamTest5457E0(t)
	current := &Waypoint{WorldPosition: unit.WorldPosition, LinkFlags: 1, Flags: WaypointFlagEnabled}
	replacement := &Waypoint{WorldPosition: types.Ptf(340, 330), LinkFlags: 1, Flags: WaypointFlagEnabled}
	update := unit.UpdateDataMonster()
	update.Aggression = 1
	update.AIStack[0].Args[0] = uintptr(unsafe.Pointer(current))
	update.AIStack[1] = AIStackItem{Action: uint32(ai.ACTION_ROAM), Args: [4]uintptr{uintptr(unsafe.Pointer(replacement)), 0, 1, 0}}
	hooks.interestingSound = func() int {
		update.AIStackIndex = 1
		return 0
	}
	var target *types.Pointf
	hooks.setDetailedPath = func(_ *Object, pos *types.Pointf) { target = pos }
	monsterActionRoam5457E0(unit, hooks)
	if target != &replacement.WorldPosition {
		t.Fatalf("selected path target %v, want the live waypoint %v", target, replacement.WorldPosition)
	}
	runtime.KeepAlive(current)
	runtime.KeepAlive(replacement)
}

func TestMonsterRoam5457E0ReadsEnemyAfterFightPush(t *testing.T) {
	unit, hooks := newMonsterRoamTest5457E0(t)
	update := unit.UpdateDataMonster()
	update.Aggression = 1
	update.CurrentEnemy = &Object{WorldPosition: types.Ptf(410, 430)}
	replacement := &Object{WorldPosition: types.Ptf(420, 440)}
	frame := uint32(100)
	hooks.frame = func() uint32 { return frame }
	var fight AIStackItem
	hooks.push = func(action ai.ActionType, _ ...any) *AIStackItem {
		fight.Action = uint32(action)
		update.CurrentEnemy = replacement
		frame = 128
		return &fight
	}
	monsterActionRoam5457E0(unit, hooks)
	if fight.Type() != ai.ACTION_FIGHT || fight.ArgPos(0) != replacement.Pos() || fight.ArgU32(2) != 128 {
		t.Fatalf("fight = %v at %v frame %d, want live target at %v frame 128", fight.Type(), fight.ArgPos(0), fight.ArgU32(2), replacement.Pos())
	}
}
