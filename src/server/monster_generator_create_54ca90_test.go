package server

import (
	"testing"
	"unsafe"
)

func TestMonsterGeneratorCreateNative54CA90UsesNativeLayout(t *testing.T) {
	first := new(Object)
	last := new(Object)
	healthSamples := [32]uint16{0: 0x9696, 1: 0x9696, 31: 0x9f9f}
	update := &MonsterGenUpdateData{
		SpawnTemplates:    [12]*Object{0: first, 11: last},
		ScriptDamage:      ScriptCallback{Flags: 0x48484848, Func: 0x52525252},
		ScriptDeath:       ScriptCallback{Flags: 0x56565656, Func: 0x60606060},
		ScriptSpawn:       ScriptCallback{Flags: 0x64646464, Func: 0x68686868},
		ScriptCollision:   ScriptCallback{Flags: 0x72727272, Func: 0x76767676},
		SpawnTriggerFlags: 0x92929292,
		HealthSamples:     healthSamples,
	}
	obj := &Object{UpdateData: unsafe.Pointer(update)}

	MonsterGeneratorCreateNative54CA90(obj)

	if update.SpawnTriggerFlags != 2 || update.ScriptDamage.Func != -1 ||
		update.ScriptDeath.Func != -1 || update.ScriptSpawn.Func != -1 ||
		update.ScriptCollision.Func != -1 {
		t.Fatalf("initialized fields = Field92:%d Func52:%#x Func60:%#x Func68:%#x Collision:%d",
			update.SpawnTriggerFlags, update.ScriptDamage.Func, update.ScriptDeath.Func, update.ScriptSpawn.Func, update.ScriptCollision.Func)
	}
	if update.SpawnTemplates[0] != first || update.SpawnTemplates[11] != last ||
		update.ScriptDamage.Flags != 0x48484848 || update.ScriptDeath.Flags != 0x56565656 ||
		update.ScriptSpawn.Flags != 0x64646464 || update.ScriptCollision.Flags != 0x72727272 ||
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
