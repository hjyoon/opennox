package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

func newRecentDamageTestWorld(t *testing.T) (*Server, *Object, *Object) {
	t.Helper()
	s := New(nil, nil, strman.New())
	t.Cleanup(s.Close)
	s.SetTickRate(30)
	s.SetFrame(100)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	s.Walls.byPos = make([]*Wall, wallsPerBucket*WallGridSize)
	s.Types.fast.unitIsPlant534A10 = 12
	attacker := &Object{
		ObjClass:      object.ClassMonster,
		TypeInd:       13,
		WorldPosition: types.Ptf(400, 320),
		UpdateData:    unsafe.Pointer(&MonsterUpdateData{}),
		TeamVal:       ObjectTeam{ID: 1},
	}
	unit := &Object{
		serverHandle:  s.handle,
		ObjClass:      object.ClassMonster,
		TypeInd:       11,
		WorldPosition: types.Ptf(300, 300),
		UpdateData:    unsafe.Pointer(&MonsterUpdateData{SightRange: 150}),
		DamageFrame:   90,
		DamageSource:  attacker,
	}
	return s, unit, attacker
}

func TestReactToRecentDamage545E60WritesOriginalPlantRange(t *testing.T) {
	_, unit, _ := newRecentDamageTestWorld(t)
	unit.TypeInd = 12
	update := unit.UpdateDataMonster()
	if got := unit.ReactToRecentDamage_545E60(); got != 1 {
		t.Fatalf("plant reaction = %d, want attack", got)
	}
	dependency := &update.AIStack[0]
	if dependency.Type() != ai.DEPENDENCY_ENEMY_CLOSER_THAN || dependency.ArgU32(0) != 0x431d7fff {
		t.Fatalf("plant dependency = %v, range bits = %08x, want original range 431d7fff", dependency.Type(), dependency.ArgU32(0))
	}
}

func TestReactToRecentDamage545E60UsesFrameAfterCancel(t *testing.T) {
	s, unit, attacker := newRecentDamageTestWorld(t)
	updatedPosition := types.Ptf(401, 322)
	action, existed := aiActions[ai.ACTION_FIGHT]
	t.Cleanup(func() {
		if existed {
			aiActions[ai.ACTION_FIGHT] = action
		} else {
			delete(aiActions, ai.ACTION_FIGHT)
		}
	})
	aiActions[ai.ACTION_FIGHT] = schedBeforeAction531B40{kind: ai.ACTION_FIGHT, callback: func(*Object) {
		s.SetFrame(107)
		attacker.WorldPosition = updatedPosition
	}}
	update := unit.UpdateDataMonster()
	update.AIStack[0] = AIStackItem{Action: uint32(ai.ACTION_FIGHT), Started: 1}
	if got := unit.ReactToRecentDamage_545E60(); got != 1 {
		t.Fatalf("damage reaction = %d, want attack", got)
	}
	dependency, fight := &update.AIStack[1], &update.AIStack[2]
	if dependency.Type() != ai.DEPENDENCY_UNDER_ATTACK || dependency.ArgU32(0) != 107 {
		t.Errorf("attack dependency = %v at %d, want under attack at 107", dependency.Type(), dependency.ArgU32(0))
	}
	if fight.Type() != ai.ACTION_FIGHT || fight.ArgPos(0) != updatedPosition || fight.ArgU32(2) != 107 {
		t.Errorf("fight = %v at %v, frame %d, want FIGHT at %v, frame 107", fight.Type(), fight.ArgPos(0), fight.ArgU32(2), updatedPosition)
	}
}

func TestReactToRecentDamage545E60WritesOnlyOriginalRoamOperands(t *testing.T) {
	_, unit, _ := newRecentDamageTestWorld(t)
	unit.DamageSource = nil
	update := unit.UpdateDataMonster()
	roam := &update.AIStack[2]
	roam.SetArgs(uint32(0x12345678), uint32(0x11223344), uint32(0x55667719), uint32(0xabcdef00))
	if got := unit.ReactToRecentDamage_545E60(); got != 0 {
		t.Fatalf("damage without attacker returned %d, want 0", got)
	}
	want := [4]uintptr{0, 0x11223344, 0x55667780, 0xabcdef00}
	if update.AIStackHead() != roam || roam.Type() != ai.ACTION_ROAM || roam.Args != want {
		t.Fatalf("roam = %v %#x, want the original operand words %#x", roam.Type(), roam.Args, want)
	}
}
