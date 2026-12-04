package server

import (
	"math"
	"testing"
	"unsafe"
)

func TestMonsterGeneratorCreateNative54CA90UsesNativeLayout(t *testing.T) {
	first := new(Object)
	last := new(Object)
	healthSamples := [32]uint16{0: 0x9696, 1: 0x9696, 31: 0x9f9f}
	update := &MonsterGenUpdateData{
		SpawnTemplates:    [12]*Object{0: first, 11: last},
		ScriptDamageFlags: 0x48484848,
		ScriptDamageFunc:  0x52525252,
		ScriptDeathFlags:  0x56565656,
		ScriptDeathFunc:   0x60606060,
		ScriptSpawnFlags:  0x64646464,
		ScriptSpawnFunc:   0x68686868,
		ScriptCollision:   ScriptCallback{Flags: 0x72727272, Func: 0x76767676},
		SpawnTriggerFlags: 0x92929292,
		HealthSamples:     healthSamples,
	}
	obj := &Object{UpdateData: unsafe.Pointer(update)}

	MonsterGeneratorCreateNative54CA90(obj)

	if update.SpawnTriggerFlags != 2 || update.ScriptDamageFunc != math.MaxUint32 ||
		update.ScriptDeathFunc != math.MaxUint32 || update.ScriptSpawnFunc != math.MaxUint32 ||
		update.ScriptCollision.Func != -1 {
		t.Fatalf("initialized fields = Field92:%d Func52:%#x Func60:%#x Func68:%#x Collision:%d",
			update.SpawnTriggerFlags, update.ScriptDamageFunc, update.ScriptDeathFunc, update.ScriptSpawnFunc, update.ScriptCollision.Func)
	}
	if update.SpawnTemplates[0] != first || update.SpawnTemplates[11] != last ||
		update.ScriptDamageFlags != 0x48484848 || update.ScriptDeathFlags != 0x56565656 ||
		update.ScriptSpawnFlags != 0x64646464 || update.ScriptCollision.Flags != 0x72727272 ||
		update.HealthSamples != healthSamples {
		t.Fatalf("neighboring native-width fields were modified: %+v", update)
	}
}

func TestRegisterObjectCreateGoDispatchesNativeObject(t *testing.T) {
	token := new(byte)
	callback := unsafe.Pointer(token)
	const name = "TestNativeCreate54CA90"
	want := new(Object)
	var got *Object
	RegisterObjectCreateGo(name, callback, func(obj *Object) {
		got = obj
	})

	CallObjectCreate(callback, want)
	if got != want {
		t.Fatalf("create object = %p, want %p", got, want)
	}
}
