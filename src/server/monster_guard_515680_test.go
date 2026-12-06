package server

import (
	"math"
	"sync/atomic"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

func TestMonsterGoPatrol515680RestoresGuardStack(t *testing.T) {
	s := new(Server)
	s.handle = atomic.AddUintptr(&serverLast, 1)
	servers.Store(s.handle, s)
	t.Cleanup(func() { servers.Delete(s.handle) })

	unit := monsterActionTestObject50A910(t)
	unit.serverHandle = s.handle
	update := unit.UpdateDataMonster()
	update.AIStackIndex = 0
	update.AIStack[0] = AIStackItem{Action: uint32(ai.ACTION_WAIT), Args: [4]uintptr{123}, Started: 1}
	update.SightRange = -1
	origin := types.Ptf(114.5, 83.25)
	facingPoint := types.Ptf(17.5, -24.125)
	sightRange := float32(233.375)

	if !s.MonsterGoPatrol515680(unit, origin, facingPoint, sightRange) {
		t.Fatal("live monster guard request was rejected")
	}
	if update.AIStackIndex != 0 {
		t.Fatalf("AIStackInd = %d, want 0", update.AIStackIndex)
	}
	head := update.AIStackHead()
	if head.Type() != ai.ACTION_GUARD {
		t.Fatalf("head = %v, want GUARD", head.Type())
	}
	if got := head.ArgPos(0); got != origin {
		t.Fatalf("guard point = %v, want %v", got, origin)
	}
	const wantDirection = 162 // GAME.EXE 005156E8 with gameplay rounding.
	if got := head.ArgU32(2); got != wantDirection {
		t.Fatalf("guard direction = %d, want %d", got, wantDirection)
	}
	if math.Float32bits(update.SightRange) != math.Float32bits(sightRange) {
		t.Fatalf("sight range bits = %#x, want %#x", math.Float32bits(update.SightRange), math.Float32bits(sightRange))
	}
}

func TestMonsterGoPatrol515680RejectsInvalidUnits(t *testing.T) {
	s := new(Server)
	tests := []struct {
		name string
		unit *Object
	}{
		{name: "nil"},
		{name: "non monster", unit: &Object{ObjClass: object.ClassPlayer}},
		{name: "missing update", unit: &Object{ObjClass: object.ClassMonster}},
		{name: "dead", unit: func() *Object {
			unit := monsterActionTestObject50A910(t)
			unit.ObjFlags = object.FlagDead
			return unit
		}()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if s.MonsterGoPatrol515680(tc.unit, types.Pointf{}, types.Pointf{}, 1) {
				t.Fatal("invalid guard request was accepted")
			}
		})
	}
}
