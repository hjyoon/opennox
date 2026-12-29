package server

import (
	"fmt"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

// GAME.EXE 0050A30F/0050A311 only store Action and Field5. In particular,
// reusing idle slot zero does not erase its timer, and unused native pointer
// arguments in the next slot survive until the caller explicitly writes them.
func TestMonsterPushAction50A260PreservesReusedSlotArguments(t *testing.T) {
	for index := -1; index <= 22; index++ {
		t.Run(fmt.Sprintf("index_%d", index), func(t *testing.T) {
			s := unitIdleTestServer515820(t)
			unit := monsterActionTestObject50A910(t)
			unit.serverHandle = s.handle
			update := unit.UpdateDataMonster()
			target := new(Object)
			for i := range update.AIStack {
				update.AIStack[i] = AIStackItem{
					Action: uint32(ai.DEPENDENCY_TIME),
					Args: [4]uintptr{
						uintptr(580 + i), uintptr(0x80000000 + uint32(i)),
						uintptr(unsafe.Pointer(target)), uintptr(0xffffffff),
					},
					Started: uint32(91 + i),
				}
			}
			update.AIStackIndex = int8(index)
			before := update.AIStack
			update.DetailedPathCount, update.DetailedPathIndex, update.WaypointCount, update.WaypointIndex = 91, 92, 93, 94
			update.AnimationFrame, update.AnimationFrameTicks, update.AnimationFinished = 1, 2, 3
			update.MoveProgressFrame, update.ActionResetFrame = 95, 96
			want := before
			want[index+1].Action = uint32(ai.DEPENDENCY_NOT_CORNERED)
			want[index+1].Started = 0

			got := unit.MonsterPushActionImpl(ai.DEPENDENCY_NOT_CORNERED, "fixture", 31)
			if got != &update.AIStack[index+1] || update.AIStackIndex != int8(index+1) || update.AIStack != want {
				t.Fatalf("push erased arguments or changed another slot: index %d, got %#v, want %#v", index, got, &want[index+1])
			}
			if update.DetailedPathCount != 0 || update.DetailedPathIndex != 0 || update.WaypointCount != 0 || update.WaypointIndex != 0 ||
				update.AnimationFrame != 0 || update.AnimationFrameTicks != 0 || update.AnimationFinished != 0 ||
				update.MoveProgressFrame != s.Frame() || update.ActionResetFrame != s.Frame() || !s.AI.StackChanged {
				t.Fatal("original action reset/stack-changed contract was lost")
			}
			runtime.KeepAlive(target)
			runtime.KeepAlive(unit)
		})
	}
}

func TestMonsterPushAction50A260IdleReplacementAndPartialArguments(t *testing.T) {
	for _, mode := range []string{"no_arguments", "one_word", "point_and_object"} {
		t.Run(mode, func(t *testing.T) {
			s := unitIdleTestServer515820(t)
			unit := monsterActionTestObject50A910(t)
			unit.serverHandle = s.handle
			update := unit.UpdateDataMonster()
			target := new(Object)
			args := [4]uintptr{580, 0x80000000, uintptr(unsafe.Pointer(target)), 0xffffffff}
			update.AIStackIndex = 0
			update.AIStack[0] = AIStackItem{Action: uint32(ai.ACTION_IDLE), Args: args, Started: 1}
			want := args
			var got *AIStackItem
			switch mode {
			case "no_arguments":
				got = unit.MonsterPushAction(ai.DEPENDENCY_NOT_CORNERED)
			case "one_word":
				got = unit.MonsterPushAction(ai.ACTION_WAIT, uint32(689))
				want[0] = 689
			case "point_and_object":
				got = unit.MonsterPushAction(ai.ACTION_MOVE_TO, types.Pointf{X: 1, Y: -2}, target)
				want[0], want[1] = 0x3f800000, 0xc0000000
			}
			if got != &update.AIStack[0] || update.AIStackIndex != 0 || got.Args != want || got.Started != 0 {
				t.Fatalf("idle replacement/partial stores = %#v at %d, want preserved args %#v and reset Field5", got, update.AIStackIndex, want)
			}
			runtime.KeepAlive(target)
			runtime.KeepAlive(unit)
		})
	}
}

func TestMonsterPushAction50A260ReturnsInsertedSlotAfterReset(t *testing.T) {
	for _, nextHead := range []int8{-1, 0, 2} {
		t.Run(fmt.Sprintf("head_%d", nextHead), func(t *testing.T) {
			s := unitIdleTestServer515820(t)
			unit := monsterActionTestObject50A910(t)
			unit.serverHandle = s.handle
			update := unit.UpdateDataMonster()
			update.AIStack[0] = AIStackItem{Action: uint32(ai.ACTION_HUNT), Args: [4]uintptr{37}}
			update.AIStack[1] = AIStackItem{Args: [4]uintptr{46, 47}, Started: 1}
			update.AIStack[2] = AIStackItem{Action: uint32(ai.ACTION_WAIT), Args: [4]uintptr{59}}
			update.AIStackIndex = 0
			before := update.AIStack
			want := AIStackItem{Action: uint32(ai.ACTION_MOVE_TO), Args: before[1].Args}

			got := unit.monsterPushActionWithReset50A260(ai.ACTION_MOVE_TO, "fixture", 0, nil, func() {
				if update.AIStackIndex != 1 || update.AIStack[1] != want {
					t.Fatalf("slot before reset = %#v at %d, want %#v at 1", update.AIStack[1], update.AIStackIndex, want)
				}
				update.AIStackIndex = nextHead
			})
			if got != &update.AIStack[1] || update.AIStackIndex != nextHead || !s.AI.StackChanged {
				t.Fatalf("push returned slot %p, head at %d, changed %v; want slot %p and head at %d", got, update.AIStackIndex, s.AI.StackChanged, &update.AIStack[1], nextHead)
			}
			got.SetArgs(uint32(71))
			want.Args[0] = 71
			before[1] = want
			if update.AIStack != before {
				t.Fatal("setting the pushed action's argument changed another slot")
			}
			runtime.KeepAlive(unit)
		})
	}
}
