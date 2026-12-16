package opennox

import (
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSpellsDurationManaBombDispatchUsesNativeRecord(t *testing.T) {
	sp := &spellsDuration{s: &Server{Server: &server.Server{}}}
	record := &server.DurSpell{EffectData1: 0x3fdccccc}
	// With no caster, the native update cancels before touching world state.
	// The C callback would read a PE32 slot from this wider record instead.
	if got := sp.callUpdate4FEEF0(legacy.SpellManaBombUpdatePointer_5310C0(), record); got != 1 {
		t.Fatalf("orphan update = %d, want 1", got)
	}
	record.GlyphCastMode = 1
	record.EffectData3 = 1
	runtime := sp.manaBombRuntime530F90()
	sp.callDestroy4FEDA0(legacy.SpellManaBombDestroyPointer_531290(), record)
	if runtime.LoadCharge(record) != nil {
		t.Fatal("destroy did not clear charge sidecar")
	}
	if record.EffectData1 != 0x3fdccccc {
		t.Fatalf("legacy PE32 slot changed: %#x", record.EffectData1)
	}
	visual := &server.Object{}
	runtime.StoreCharge(record, visual)
	if runtime.LoadCharge(record) != visual {
		t.Fatal("charge sidecar lost native object")
	}
	sp.Free()
	if runtime.LoadCharge(record) != nil {
		t.Fatal("duration cleanup did not clear charge sidecar")
	}
}

func TestDurationSpellTypesAndTargetLimitsUsePE32Storage(t *testing.T) {
	sp := &spellsDuration{s: &Server{Server: &server.Server{}}}
	wake := sp.blinkRuntime530310()
	charge := sp.manaBombRuntime530F90()
	undead := sp.turnUndeadRuntime531310()
	chain := sp.chainLightningRuntime52F820()
	caches := memmap.PtrT[[4]uint32](0x5D4594, 0x833C00-0x5D4594)
	targetLimits := memmap.PtrT[[6]uint32](0x587000, 0x5C691C-0x587000)
	oldCaches, oldLimits := *caches, *targetLimits
	t.Cleanup(func() { *caches, *targetLimits = oldCaches, oldLimits })

	*caches = [4]uint32{71, 82, 93, 105}
	if wake.WakeType != &caches[0] || undead.CreateType != &caches[2] || undead.DestroyType != &caches[3] {
		t.Fatal("duration runtime does not address the original type words")
	}
	if got := charge.LoadTypeID(); got != 82 {
		t.Fatalf("charge type = %d, want 82 from the live cache", got)
	}
	charge.StoreTypeID(83)
	if want := ([4]uint32{71, 83, 93, 105}); *caches != want {
		t.Fatalf("type caches after charge write = %v, want %v", *caches, want)
	}
	*targetLimits = [6]uint32{10, 11, 12, 13, 14, 15}
	for level, want := range targetLimits {
		if got := chain.TargetLimit(uint32(level)); got != want {
			t.Errorf("level %d target limit = %d, want %d", level, got, want)
		}
	}
}
