package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func randomWalkTestObject545020(t *testing.T) *Object {
	t.Helper()
	unit, freeUnit := alloc.NewHigh(Object{})
	update, freeUpdate := alloc.NewHigh(MonsterUpdateData{})
	t.Cleanup(freeUpdate)
	t.Cleanup(freeUnit)
	unit.ObjClass = object.ClassMonster
	unit.UpdateData = unsafe.Pointer(update)
	unit.MovementSpeed = 2.5
	unit.FacingDirection = 250
	unit.NextFacingDirection = 1
	unit.WorldPosition = types.Ptf(100, 200)
	update.AIStackIndex = 0
	update.AIStack[0].Action = uint32(ai.ACTION_RANDOM_WALK)
	def, freeDef := alloc.NewHigh(MonsterDef{})
	t.Cleanup(freeDef)
	def.RunSpeedMultiplier = 1.75
	update.MonsterDef = def
	return unit
}

func TestMonsterActionRandomWalk545020WrapsAndAvoidsLava(t *testing.T) {
	unit := randomWalkTestObject545020(t)
	var probe types.Pointf
	moveAudioCalls := 0
	if !monsterActionRandomWalk545020(unit, monsterActionRandomWalkHooks545020{
		Nearest: true, // Preserve this historical test's nearest-mode expectations.
		random: func(min, max int) int {
			if min != -20 || max != 20 {
				t.Fatalf("random bounds = %d..%d", min, max)
			}
			return 20
		},
		tileAt: func(got types.Pointf) int {
			probe = got
			return 6
		},
		moveAudio: func(got *Object) {
			if got != unit {
				t.Fatalf("move-audio unit = %p, want %p", got, unit)
			}
			moveAudioCalls++
		},
	}) {
		t.Fatal("random-walk action was not handled")
	}
	// 250 + 20 wraps to 14; lava rotates that direction by another 64.
	const wantDirection = Dir16(78)
	if unit.FacingDirection != wantDirection || unit.NextFacingDirection != wantDirection {
		t.Fatalf("directions = %d/%d, want %d", unit.FacingDirection, unit.NextFacingDirection, wantDirection)
	}
	probeCosine, probeSine := SinCosDir(14)
	wantProbe := types.Ptf(100+30*probeCosine, 200+30*probeSine)
	if probe != wantProbe {
		t.Fatalf("tile probe = %v, want %v", probe, wantProbe)
	}
	cosine, sine := SinCosDir(byte(wantDirection))
	if math.Float32bits(unit.MovementForce.X) != math.Float32bits(float32(2.5*float64(cosine))) ||
		math.Float32bits(unit.MovementForce.Y) != math.Float32bits(float32(2.5*float64(sine))) {
		t.Fatalf("force = %v", unit.MovementForce)
	}
	if moveAudioCalls != 1 {
		t.Fatalf("move-audio calls = %d, want 1", moveAudioCalls)
	}
}

func TestMonsterActionRandomWalk545020RunningAndFlying(t *testing.T) {
	unit := randomWalkTestObject545020(t)
	unit.ObjSubClass = object.SubClass(0x400)
	unit.UpdateDataMonster().StatusFlags = object.MonStatusRunning
	tileCalls := 0
	if !monsterActionRandomWalk545020(unit, monsterActionRandomWalkHooks545020{
		Nearest: true, // Startup ToZero is covered by the sealed original fixture.
		random:  func(int, int) int { return -20 },
		tileAt: func(types.Pointf) int {
			tileCalls++
			return 6
		},
	}) {
		t.Fatal("running random-walk action was not handled")
	}
	if tileCalls != 0 {
		t.Fatalf("flying monster tile probes = %d, want 0", tileCalls)
	}
	const wantDirection = byte(230)
	cosine, sine := SinCosDir(wantDirection)
	speed := float64(float32(2.5)) * float64(float32(1.75))
	if unit.FacingDirection != Dir16(wantDirection) || unit.NextFacingDirection != Dir16(wantDirection) ||
		math.Float32bits(unit.MovementForce.X) != math.Float32bits(float32(speed*float64(cosine))) ||
		math.Float32bits(unit.MovementForce.Y) != math.Float32bits(float32(speed*float64(sine))) {
		t.Fatalf("running state = dir %d/%d force %v", unit.FacingDirection, unit.NextFacingDirection, unit.MovementForce)
	}
}

func TestMonsterActionRandomWalk545020RejectsWrongHead(t *testing.T) {
	unit := randomWalkTestObject545020(t)
	unit.UpdateDataMonster().AIStack[0].Action = uint32(ai.ACTION_GUARD)
	before := *unit
	if monsterActionRandomWalk545020(unit, monsterActionRandomWalkHooks545020{random: func(int, int) int { return 0 }}) {
		t.Fatal("non-random-walk head was handled")
	}
	if *unit != before {
		t.Fatal("rejected action changed the unit")
	}
}
