package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestMonsterActionCast5413B0ObjectRecoilPreservesNativeTarget(t *testing.T) {
	update := &MonsterUpdateData{
		AIStackIndex:     0,
		AnimationFrame:   3,
		SpellAimAccuracy: 0.5,
		MonsterDef:       &MonsterDef{MissileAttackFrame: 3},
	}
	unit := &Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(update), WorldPosition: types.Ptf(4, 5)}
	target := &Object{WorldPosition: types.Ptf(50, 80), HorizontalVelocity: types.Ptf(2, -3)}
	update.AIStack[0].Args[0] = 42
	update.AIStack[0].Args[2] = uintptr(unsafe.Pointer(target))
	var randomCalls [][2]float32
	var gotArg SpellAcceptArg
	var gotID int32
	(&Server{}).MonsterActionCast5413B0(unit, 0, MonsterActionCastRuntime5413B0{
		RandomFloat: func(min, max float32) float64 {
			randomCalls = append(randomCalls, [2]float32{min, max})
			return 0.25
		},
		CastSpell: func(id int32, caster *Object, arg *SpellAcceptArg) {
			if caster != unit {
				t.Fatalf("caster = %p, want %p", caster, unit)
			}
			gotID, gotArg = id, *arg
		},
	})
	if gotID != 42 || gotArg.Obj != target {
		t.Fatalf("cast id/target = %d/%p, want 42/%p", gotID, gotArg.Obj, target)
	}
	if len(randomCalls) != 3 || randomCalls[0] != [2]float32{0.5, 1.5} ||
		randomCalls[1] != [2]float32{-60, 60} || randomCalls[2] != [2]float32{-60, 60} {
		t.Fatalf("random calls = %v", randomCalls)
	}
	if gotArg.Pos != (types.Ptf(47.15, 84.65)) {
		t.Fatalf("recoil position = %v", gotArg.Pos)
	}
	if unit.NextFacingDirection != DirFromVec(gotArg.Pos.Sub(unit.WorldPosition)) {
		t.Fatalf("direction = %d", unit.NextFacingDirection)
	}
}

func TestMonsterActionCast5413B0LocationAndGates(t *testing.T) {
	update := &MonsterUpdateData{
		AIStackIndex:   0,
		AnimationFrame: 2,
		MonsterDef:     &MonsterDef{MissileAttackFrame: 2},
	}
	update.AIStack[0].SetArgs(uint32(18), uint32(0), types.Ptf(20, 30))
	unit := &Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(update)}
	var calls int
	runtime := MonsterActionCastRuntime5413B0{CastSpell: func(id int32, caster *Object, arg *SpellAcceptArg) {
		calls++
		if id != 18 || caster != unit || arg.Obj != nil || arg.Pos != (types.Ptf(20, 30)) {
			t.Fatalf("cast = %d/%p/%+v", id, caster, arg)
		}
	}}
	s := &Server{}
	s.MonsterActionCast5413B0(unit, 1, runtime)
	if calls != 1 {
		t.Fatalf("casts = %d, want 1", calls)
	}
	update.AnimationFrameTicks = 1
	s.MonsterActionCast5413B0(unit, 1, runtime)
	update.AnimationFrameTicks = 0
	unit.Buffs = 1 << ENCHANT_ANTI_MAGIC
	s.MonsterActionCast5413B0(unit, 1, runtime)
	if calls != 1 {
		t.Fatalf("gated casts = %d, want 1", calls)
	}
}

func TestMonsterActionCast5413B0ReadsSpellFromCapturedHeadAfterBuff(t *testing.T) {
	update := &MonsterUpdateData{
		AIStackIndex:   0,
		AnimationFrame: 4,
		MonsterDef:     &MonsterDef{MissileAttackFrame: 4},
	}
	target := types.Ptf(40, 90)
	update.AIStack[0].SetArgs(uint32(18), 0, target)
	update.AIStack[1].SetArgs(uint32(25), 0, types.Ptf(1, 2))
	unit := &Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(update)}
	spellWord := uint32(0xfedcba98)
	var casts int
	MonsterActionCastNative5413B0(unit, 1, MonsterCastRuntime541300{
		Buff: func(_ *Object, buff int32) int32 {
			if buff != 29 {
				t.Fatalf("buff check = %d, want 29", buff)
			}
			update.AIStackIndex = 1
			update.AIStack[0].SetArgs(spellWord, 0, types.Ptf(80, 170))
			return 0
		},
		Direction: func(_ *Object, pos *types.Pointf) {
			if *pos != target {
				t.Fatalf("cast direction target = %v, want %v", *pos, target)
			}
		},
		Cast: func(id int32, caster *Object, arg *SpellAcceptArg) int32 {
			casts++
			if id != int32(spellWord) || caster != unit || arg.Obj != nil || arg.Pos != target {
				t.Fatalf("cast = %d/%p/%+v, want %d/%p/%v", id, caster, arg, int32(spellWord), unit, target)
			}
			return 1
		},
	})
	if casts != 1 {
		t.Fatalf("casts = %d, want 1", casts)
	}
}

func TestMonsterActionCast5413B0EarlyFrameSound(t *testing.T) {
	update := &MonsterUpdateData{
		AIStackIndex:   0,
		AnimationFrame: 1,
		MonsterDef:     &MonsterDef{MissileAttackFrame: 4},
	}
	var soundSet [16]uint32
	soundSet[14] = 913
	update.SoundSet = unsafe.Pointer(&soundSet)
	unit := &Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(update)}
	var got uint32
	(&Server{}).MonsterActionCast5413B0(unit, 0, MonsterActionCastRuntime5413B0{
		AudioEvent: func(id uint32, obj *Object) {
			if obj != unit {
				t.Fatalf("audio object = %p, want %p", obj, unit)
			}
			got = id
		},
	})
	if got != 913 {
		t.Fatalf("sound = %d, want 913", got)
	}
}
