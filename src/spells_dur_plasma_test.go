package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSpellsDurationPlasmaCreateNativeDispatch(t *testing.T) {
	callback := legacy.SpellPlasmaCreatePointer_531580()
	if _, ok := durationSpells.create.Lookup(callback); !ok {
		t.Fatal("missing Go callback for Plasma creation")
	}
	sp := &spellsDuration{s: &Server{Server: &server.Server{}}}
	r := &server.DurSpell{EffectData0: -1, EffectData1: 999, Target: &server.Object{}}
	if got := sp.callCreate4FEBA0(callback, r); got != 0 {
		t.Fatal(got)
	}
	if r.EffectData0 != 0 || r.EffectData1 != 0 || r.Target != nil {
		t.Fatal("native record initialization missing")
	}
}

func TestSpellsDurationPlasmaUpdateNativeDispatch(t *testing.T) {
	callback := legacy.SpellPlasmaUpdatePointer_531600()
	if _, ok := durationSpells.update.Lookup(callback); !ok {
		t.Fatal("missing Go callback for Plasma update")
	}
	sp := &spellsDuration{s: &Server{Server: &server.Server{}}}
	r := &server.DurSpell{PlasmaRayTargetPE32: 0xabcdef, EffectData0: 0x123456, EffectData1: 0x87654321}
	if got := sp.callUpdate4FEEF0(callback, r); got != 1 {
		t.Fatal(got)
	}
	if r.PlasmaRayTargetPE32 != 0xabcdef || r.EffectData0 != 0x123456 || r.EffectData1 != 0x87654321 {
		t.Fatal("orphan cancellation changed PE32 scalar slots")
	}
}

func TestSpellsDurationPlasmaDestroyNativeDispatch(t *testing.T) {
	callback := legacy.SpellPlasmaDestroyPointer_5319E0()
	if _, ok := durationSpells.destroy.Lookup(callback); !ok {
		t.Fatal("missing Go callback for Plasma cleanup")
	}
	sp := &spellsDuration{s: &Server{Server: &server.Server{}}}
	r := &server.DurSpell{EffectData0: 0x13579}
	data := &server.WandUseData{Flags: 0x87654324}
	wand := &server.Object{}
	wand.UseData.Ptr = unsafe.Pointer(data)
	rt := sp.plasmaRuntime531580()
	rt.StoreWeapon(r, wand)
	sp.callDestroy4FEDA0(callback, r)
	if rt.LoadWeapon(r) != nil || data.Flags != 0x87654320 || r.EffectData0 != 0x13579 {
		t.Fatal("native destroy lost flags or retained wand")
	}
}

func TestSpellsDurationPlasmaFreeClearsNativeSidecars(t *testing.T) {
	sp := &spellsDuration{s: &Server{Server: &server.Server{}}}
	r, wand, target := &server.DurSpell{}, &server.Object{}, &server.Object{}
	rt := sp.plasmaRuntime531580()
	rt.StoreWeapon(r, wand)
	rt.StoreRayTarget(r, target)
	if rt.LoadWeapon(r) != wand || rt.LoadRayTarget(r) != target {
		t.Fatal("native pointers lost")
	}
	sp.Free()
	if rt.LoadWeapon(r) != nil || rt.LoadRayTarget(r) != nil {
		t.Fatal("Free retained Plasma sidecars")
	}
}
