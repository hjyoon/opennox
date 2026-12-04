package opennox

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSpellsDurationOvalShieldDispatchUsesNativeRecord(t *testing.T) {
	sp := &spellsDuration{s: &Server{Server: &server.Server{}}}
	record := &server.DurSpell{}
	record.CastOrigin.X = math.Float32frombits(0x3fdccccc) // The crash's exact misread pointer bits.
	if got := sp.callCreate4FEBA0(legacy.SpellOvalShieldCreatePointer_531490(), record); got != 1 {
		t.Fatalf("nil target create = %d, want 1", got)
	}
	if got := sp.callUpdate4FEEF0(legacy.SpellOvalShieldUpdatePointer_5314F0(), record); got != 1 {
		t.Fatalf("nil target update = %d, want 1", got)
	}
	sp.callDestroy4FEDA0(legacy.SpellOvalShieldDestroyPointer_531560(), record)

	target := &server.Object{ObjClass: object.Class(4), ObjFlags: object.Flags(0x20)}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(target)) <= 0xffffffff {
		t.Fatal("expected a target pointer above 4 GiB")
	}
	record.Target = target
	if got := sp.callUpdate4FEEF0(legacy.SpellOvalShieldUpdatePointer_5314F0(), record); got != 1 {
		t.Fatalf("flagged target update = %d, want 1", got)
	}
}
