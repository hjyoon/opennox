package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

func TestMonsterAnimationIndex533790(t *testing.T) {
	tests := []struct {
		name                 string
		action               ai.ActionType
		status               object.MonsterStatus
		mimic, plant, zombie bool
		enemy                bool
		want                 int
	}{
		{name: "idle", action: ai.ACTION_IDLE, want: 8},
		{name: "move", action: ai.ACTION_MOVE_TO, want: 12},
		{name: "running move", action: ai.ACTION_MOVE_TO, status: object.MonStatusRunning, want: 13},
		{name: "melee", action: ai.ACTION_MELEE_ATTACK, want: 1},
		{name: "missile", action: ai.ACTION_MISSILE_ATTACK, want: 3},
		{name: "spell", action: ai.ACTION_CAST_DURATION_SPELL, want: 7},
		{name: "block", action: ai.ACTION_WEAPON_BLOCK, want: 5},
		{name: "block finish", action: ai.ACTION_BLOCK_FINISH, want: 6},
		{name: "flee", action: ai.ACTION_FLEE, want: 13},
		{name: "dying", action: ai.ACTION_DYING, want: 9},
		{name: "dead", action: ai.ACTION_DEAD, want: 10},
		{name: "morph in", action: ai.ACTION_MORPH_INTO_CHEST, want: 14},
		{name: "morph back", action: ai.ACTION_MORPH_BACK_TO_SELF, want: 15},
		{name: "morphed mimic idle", action: ai.ACTION_IDLE, status: object.MonStatusMorphed, mimic: true, want: 0},
		{name: "plant idle", action: ai.ACTION_IDLE, plant: true, want: 14},
		{name: "plant with enemy", action: ai.ACTION_IDLE, plant: true, enemy: true, want: 8},
		{name: "burning zombie death", action: ai.ACTION_DYING, status: object.MonStatusOnFire, zombie: true, want: 15},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			update := &MonsterUpdateData{AIStackIndex: 0, StatusFlags: tc.status}
			update.AIStack[0].Action = uint32(tc.action)
			if tc.enemy {
				update.CurrentEnemy = &Object{}
			}
			if got := monsterAnimationIndex533790(update, tc.mimic, tc.plant, tc.zombie); got != tc.want {
				t.Fatalf("animation = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestMonsterUpdateNonNPCAnim50A850(t *testing.T) {
	animations := new([16]MonsterAnim)
	animations[8] = MonsterAnim{frameCount: 2, frameDelay: 1}
	update := &MonsterUpdateData{AnimationTable: animations}

	monsterUpdateNonNPCAnim50A850(update, 8)
	if update.AnimationFrameCount != 2 || update.AnimationFrame != 0 || update.AnimationFrameTicks != 1 || update.AnimationFinished != 0 {
		t.Fatalf("first tick = %d/%d/%d/%d, want 2/0/1/0", update.AnimationFrameCount, update.AnimationFrame, update.AnimationFrameTicks, update.AnimationFinished)
	}
	monsterUpdateNonNPCAnim50A850(update, 8)
	monsterUpdateNonNPCAnim50A850(update, 8)
	monsterUpdateNonNPCAnim50A850(update, 8)
	if update.AnimationFrame != 1 || update.AnimationFrameTicks != 0 || update.AnimationFinished != 1 {
		t.Fatalf("terminal tick = frame:%d sub:%d done:%d, want 1/0/1", update.AnimationFrame, update.AnimationFrameTicks, update.AnimationFinished)
	}
}

func TestMonsterUpdateNonNPCAnim50A850Loops(t *testing.T) {
	animations := new([16]MonsterAnim)
	animations[8] = MonsterAnim{frameCount: 1, loopFlag: 1}
	update := &MonsterUpdateData{AnimationTable: animations}
	monsterUpdateNonNPCAnim50A850(update, 8)
	if update.AnimationFrame != 0 || update.AnimationFrameTicks != 0 || update.AnimationFinished != 0 {
		t.Fatalf("loop state = %d/%d/%d, want 0/0/0", update.AnimationFrame, update.AnimationFrameTicks, update.AnimationFinished)
	}
}

func TestMonsterUpdateNonNPCAnim50A850ZeroFrames(t *testing.T) {
	animations := new([16]MonsterAnim)
	update := &MonsterUpdateData{AnimationTable: animations}
	monsterUpdateNonNPCAnim50A850(update, 8)
	if update.AnimationFrameCount != 0 || update.AnimationFinished != 1 {
		t.Fatalf("zero-frame state = frames:%d done:%d, want 0/1", update.AnimationFrameCount, update.AnimationFinished)
	}
}

func TestMonsterUpdateNPCAnim50A850GuardCompletesEmptyAnimation(t *testing.T) {
	s := &Server{}
	update := &MonsterUpdateData{AIStackIndex: 0}
	update.AIStack[0].Action = uint32(ai.ACTION_GUARD)
	unit := &Object{
		ObjClass:    object.ClassMonster,
		ObjSubClass: object.SubClass(object.MonsterNPC),
		UpdateData:  unsafe.Pointer(update),
	}

	if !s.MonsterUpdateNPCAnim50A850(unit) {
		t.Fatal("NPC animation was not handled natively")
	}
	if update.AnimationFrameCount != 0 || update.AnimationFinished != 1 {
		t.Fatalf("guard animation = frames:%d done:%d, want 0/1", update.AnimationFrameCount, update.AnimationFinished)
	}
}

func TestMonsterUpdateNPCAnim50A850UsesPlayerFrames(t *testing.T) {
	s := &Server{}
	s.Types.playerAnimTimings_753430 = make([]playerAnimTiming, player.AnimationTimingCount)
	s.Types.playerAnimTimings_753430[21] = playerAnimTiming{frameCount: 3, frameDelay: 1}
	update := &MonsterUpdateData{AIStackIndex: 0}
	update.AIStack[0].Action = uint32(ai.ACTION_CAST_SPELL_ON_OBJECT)
	unit := &Object{
		ObjClass:    object.ClassMonster,
		ObjSubClass: object.SubClass(object.MonsterNPC),
		UpdateData:  unsafe.Pointer(update),
	}

	for range 6 {
		if !s.MonsterUpdateNPCAnim50A850(unit) {
			t.Fatal("NPC animation was not handled natively")
		}
	}
	if update.AnimationFrameCount != 3 || update.AnimationFrame != 2 || update.AnimationFrameTicks != 0 || update.AnimationFinished != 1 {
		t.Fatalf("spell animation = %d/%d/%d/%d, want 3/2/0/1", update.AnimationFrameCount, update.AnimationFrame, update.AnimationFrameTicks, update.AnimationFinished)
	}
}

func TestMonsterUpdateNPCAnim50A850AttackDefersCompletionToWeapon(t *testing.T) {
	// Sealed GAME.EXE 0050A87E clears byte +483 for BOTH attacks before
	// testing its previous value. PlayerAttack owns their frame/completion.
	for _, action := range []ai.ActionType{ai.ACTION_MELEE_ATTACK, ai.ACTION_MISSILE_ATTACK} {
		for _, done := range []byte{0, 1, 255} {
			s := &Server{}
			update := &MonsterUpdateData{AIStackIndex: 0, AnimationFrameCount: 7, AnimationFrame: 3, AnimationFrameTicks: 2, AnimationFinished: done}
			update.AIStack[0].Action = uint32(action)
			unit := &Object{
				ObjClass:    object.ClassMonster,
				ObjSubClass: object.SubClass(object.MonsterNPC),
				UpdateData:  unsafe.Pointer(update),
			}
			want := *update
			want.AnimationFinished = 0
			for tick := 0; tick < 6; tick++ {
				if !s.MonsterUpdateNPCAnim50A850(unit) || *update != want {
					t.Fatalf("action=%v prior-done=%d tick=%d attack animation=%d/%d/%d/%d, want 7/3/2/0 with no other stores", action, done, tick, update.AnimationFrameCount, update.AnimationFrame, update.AnimationFrameTicks, update.AnimationFinished)
				}
			}
		}
	}
}

func TestMonsterUpdateNPCAnim50A850CompletedNonAttackRemainsStopped(t *testing.T) {
	for _, action := range []ai.ActionType{ai.ACTION_GUARD, ai.ACTION_CAST_SPELL_ON_OBJECT, ai.ACTION_DYING} {
		update := &MonsterUpdateData{AIStackIndex: 0, AnimationFrameCount: 7, AnimationFrame: 3, AnimationFrameTicks: 2, AnimationFinished: 1}
		update.AIStack[0].Action = uint32(action)
		unit := &Object{ObjClass: object.ClassMonster, ObjSubClass: object.SubClass(object.MonsterNPC), UpdateData: unsafe.Pointer(update)}
		before := *update
		if !new(Server).MonsterUpdateNPCAnim50A850(unit) || *update != before {
			t.Fatalf("completed nonattack action %v advanced", action)
		}
	}
}
