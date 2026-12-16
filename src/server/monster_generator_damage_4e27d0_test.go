package server

import (
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestMonsterGeneratorDamageEarlyFlags4E27D0(t *testing.T) {
	for _, flags := range []object.Flags{object.FlagDead, object.FlagDestroyed, object.FlagDead | object.FlagDestroyed} {
		target := &Object{ObjFlags: flags}
		if got := MonsterGeneratorDamageNative4E27D0(target, nil, nil, 7, 0, MonsterGeneratorDamageNativeRuntime4E27D0{}); got != 0 {
			t.Fatalf("flags %#x result = %d, want 0", flags, got)
		}
	}
}

func TestMonsterGeneratorDamageOrderedHighHealthPath4E27D0(t *testing.T) {
	target := &Object{DamageFrame: 10, HealthData: &HealthData{Cur: 250, Max: 300}}
	var calls []string
	rt := MonsterGeneratorDamageNativeRuntime4E27D0{
		Frame: func() uint32 {
			calls = append(calls, "frame")
			return 11
		},
		GetHP: func(unit *Object) uint16 {
			calls = append(calls, "hp")
			return unit.HealthData.Cur
		},
		Default: func(*Object, *Object, *Object, int32, int32) int32 {
			calls = append(calls, "damage")
			return -17
		},
	}
	returned := MonsterGeneratorDamageNative4E27D0(target, nil, nil, -17, int32(object.DamageElectric), rt)
	if want := []string{"frame", "hp", "damage", "hp"}; returned != -17 || !slices.Equal(calls, want) {
		t.Fatalf("result/calls = %d/%v, want -17/%v", returned, calls, want)
	}
}

func TestMonsterGeneratorDamageEffectCadenceAndPositions4E27D0(t *testing.T) {
	weapon := &Object{WorldPosition: types.Ptf(13, 24)}
	for _, test := range []struct {
		name        string
		frame       uint32
		effectFrame uint32
		weapon      *Object
		wantFX      bool
		wantXBits   uint32
		wantYBits   uint32
	}{
		{name: "recent", frame: 29, effectFrame: 10},
		{name: "unsigned wrap remains recent", frame: 1, effectFrame: math.MaxUint32 - 15},
		{name: "periodic target position", frame: 30, effectFrame: 30, wantFX: true, wantXBits: 0x41200000, wantYBits: 0x41a00000},
		{name: "old hit weapon direction", frame: 31, effectFrame: 10, weapon: weapon, wantFX: true, wantXBits: 0x41b9a7fa, wantYBits: 0x42166101},
	} {
		t.Run(test.name, func(t *testing.T) {
			target := &Object{
				DamageFrame: test.effectFrame, WorldPosition: types.Ptf(10, 20),
				HealthData: &HealthData{Cur: 250, Max: 300},
			}
			var fxCalls, audioCalls int
			rt := MonsterGeneratorDamageNativeRuntime4E27D0{
				Frame: func() uint32 { return test.frame },
				PointFX: func(op, subtype byte, point *types.Pointf) {
					fxCalls++
					if op != 0xf0 || subtype != 26 || (point == &target.WorldPosition) != (test.weapon == nil) {
						t.Fatalf("effect opcode/subtype/point = %#x/%d/%p", op, subtype, point)
					}
					if x, y := math.Float32bits(point.X), math.Float32bits(point.Y); x != test.wantXBits || y != test.wantYBits {
						t.Fatalf("point bits = %#08x/%#08x, want %#08x/%#08x", x, y, test.wantXBits, test.wantYBits)
					}
				},
				Audio: func(id int32, unit *Object) {
					audioCalls++
					if id != 1001 || unit != target {
						t.Fatalf("audio ID/target = %d/%p, want 1001/%p", id, unit, target)
					}
				},
				GetHP:   UnitGetHP4EE780,
				Default: func(*Object, *Object, *Object, int32, int32) int32 { return 0 },
			}
			MonsterGeneratorDamageNative4E27D0(target, nil, test.weapon, 1, int32(object.DamageBlade), rt)
			if audioCalls != fxCalls || (fxCalls == 1) != test.wantFX || fxCalls > 1 {
				t.Fatalf("audio/fx calls = %d/%d, want effects %t", audioCalls, fxCalls, test.wantFX)
			}
		})
	}
}

func TestMonsterGeneratorDamageCachesScriptAndReloadsHealth4E27D0(t *testing.T) {
	initialUpdate, replacementUpdate := new(MonsterGenUpdateData), new(MonsterGenUpdateData)
	target := &Object{
		UpdateData: unsafe.Pointer(initialUpdate), DamageFrame: 10,
		HealthData: &HealthData{Cur: 601, Max: 900},
	}
	source, weapon := new(Object), new(Object)
	var calls []string
	rt := MonsterGeneratorDamageNativeRuntime4E27D0{
		Frame: func() uint32 { return 11 },
		GetHP: UnitGetHP4EE780,
		Default: func(gotTarget, gotSource, gotWeapon *Object, damage, typ int32) int32 {
			calls = append(calls, "damage")
			if gotTarget != target || gotSource != source || gotWeapon != weapon || damage != -23 || typ != int32(object.DamageFlame) {
				t.Fatalf("default args = %p/%p/%p/%d/%d", gotTarget, gotSource, gotWeapon, damage, typ)
			}
			target.UpdateData = unsafe.Pointer(replacementUpdate)
			target.HealthData.Cur = 600
			return 0x1234
		},
		Script: func(block *ScriptCallback, gotSource, gotTarget *Object, event ScriptEventType) {
			calls = append(calls, "script")
			wantBlock := (*ScriptCallback)(unsafe.Pointer(&initialUpdate.ScriptDamageFlags))
			if block != wantBlock || gotSource != source || gotTarget != target || event != NoxEventGeneratorDamage {
				t.Fatalf("script args = %p/%p/%p/%d", block, gotSource, gotTarget, event)
			}
			target.HealthData = &HealthData{Cur: 99, Max: 300}
		},
		SetStatus: func(unit *Object, mask uint32) {
			calls = append(calls, "set")
			if unit != target || mask != 0x200 {
				t.Fatalf("status target/mask = %p/%#x, want %p/0x200", unit, mask, target)
			}
			unit.XStatusFlags |= mask
		},
	}
	returned := MonsterGeneratorDamageNative4E27D0(target, source, weapon, -23, int32(object.DamageFlame), rt)
	want := []string{"damage", "script", "set"}
	if returned != 0x1234 || !slices.Equal(calls, want) || target.XStatusFlags != 0x200 {
		t.Fatalf("result/calls/status = %#x/%v/%#x, want 0x1234/%v/0x200", returned, calls, target.XStatusFlags, want)
	}
}

func TestMonsterGeneratorDamageHealthBandsAndLiveStatus4E27D0(t *testing.T) {
	for _, test := range []struct {
		name       string
		current    uint16
		status     uint32
		wantStatus uint32
		wantCalls  []string
		markLow    bool
	}{
		{name: "above two thirds", current: 200},
		{name: "at two thirds", current: 199, wantStatus: 0x100, wantCalls: []string{"set"}},
		{name: "above one third", current: 100, wantStatus: 0x100, wantCalls: []string{"set"}},
		{name: "middle already marked", current: 100, status: 0x100, wantStatus: 0x100},
		{name: "at one third", current: 99, status: 0x100, wantStatus: 0x200, wantCalls: []string{"unset", "set"}},
		{name: "low marked by unset callback", current: 99, status: 0x100, wantStatus: 0x200, wantCalls: []string{"unset"}, markLow: true},
		{name: "low already marked", current: 10, status: 0x200, wantStatus: 0x200},
	} {
		t.Run(test.name, func(t *testing.T) {
			target := &Object{
				DamageFrame: 10, XStatusFlags: test.status,
				HealthData: &HealthData{Cur: test.current, Max: 300},
			}
			var calls []string
			rt := MonsterGeneratorDamageNativeRuntime4E27D0{
				Frame:   func() uint32 { return 11 },
				GetHP:   UnitGetHP4EE780,
				Default: func(*Object, *Object, *Object, int32, int32) int32 { return 0 },
				SetStatus: func(unit *Object, mask uint32) {
					calls = append(calls, "set")
					unit.XStatusFlags |= mask
				},
				UnsetStatus: func(unit *Object, mask uint32) {
					calls = append(calls, "unset")
					unit.XStatusFlags &^= mask
					if test.markLow {
						unit.XStatusFlags |= 0x200
					}
				},
			}
			MonsterGeneratorDamageNative4E27D0(target, nil, nil, 1, int32(object.DamageBlade), rt)
			if !slices.Equal(calls, test.wantCalls) || target.XStatusFlags != test.wantStatus {
				t.Fatalf("calls/status = %v/%#x, want %v/%#x", calls, target.XStatusFlags, test.wantCalls, test.wantStatus)
			}
		})
	}
}
