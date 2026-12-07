package opennox

import (
	"testing"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptObjectiveTypeUsesOriginalWord_516D70(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	unit := &server.Object{ScriptIDVal: 21, TypeInd: 0xffff}
	world.Objs.List = unit
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(func() {
		legacy.ClearScriptObjectCache_511E20()
		world.Objs.List = nil
	})

	const sentinel uint32 = 0x7fd09999
	for _, tc := range []struct {
		builtin asm.Builtin
		offset  uintptr
	}{
		{asm.BuiltinIsGameBall, scriptGameBallTypeOffset_81B170},
		{asm.BuiltinIsCrown, scriptCrownTypeOffset_81B174},
	} {
		cache := memmap.PtrUint32(0x5D4594, tc.offset)
		old := *cache
		t.Cleanup(func() { *cache = old })
		*cache = 0
		if got := runClassicMapTargetBuiltin(t, world, "Missing%39%13%-22", "", tc.builtin, 1, sentinel, 999); got != sentinel || *cache != 0 {
			t.Fatalf("builtin %d missing handle returned %#x with cache %#x, want sentinel and zero cache", tc.builtin, got, *cache)
		}
		*cache = 0xffff
		if got := runClassicMapTargetBuiltin(t, world, "RawType", "", tc.builtin, 1, sentinel, 21); got != 1 {
			t.Fatalf("builtin %d with matching raw type 0xffff = %d, want 1", tc.builtin, got)
		}
		*cache = 0x1ffff
		if got := runClassicMapTargetBuiltin(t, world, "FullCache", "", tc.builtin, 1, sentinel, 21); got != 0 {
			t.Fatalf("builtin %d with a nonzero high cache word = %d, want 0", tc.builtin, got)
		}
	}
}
