package opennox

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptFacingMatchesGAMEEXE(t *testing.T) {
	host := newClassicMapTargetTestServer(t)
	actor := &server.Object{ScriptIDVal: 21, FacingDirection: 0x8000, NextFacingDirection: 0x5a5a}
	target := &server.Object{ScriptIDVal: 22, WorldPosition: types.Ptf(
		math.Float32frombits(0xbf7ffb11), math.Float32frombits(0x3c490ec3),
	)}
	host.Objs.List = actor
	actor.ObjNext = target
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	for _, tc := range []struct {
		handle, want uint32
	}{{21, 0xffff8000}, {99, 0}} {
		if got := runClassicMapTargetBuiltin(t, host, "ReadFacing", "", asm.BuiltinGetDirection, 1, tc.handle); got != tc.want {
			t.Fatalf("GetDirection(%d) = %#08x, want %#08x", tc.handle, got, tc.want)
		}
	}

	runClassicMapTargetBuiltin(t, host, "SetFacing", "", asm.BuiltinLookWithAngle, 0, 21, 0xfffffeff)
	if actor.FacingDirection != 255 || actor.NextFacingDirection != 255 {
		t.Fatalf("LookWithAngle(-257) set %d/%d, want 255/255", actor.FacingDirection, actor.NextFacingDirection)
	}
	runClassicMapTargetBuiltin(t, host, "FaceMissingTarget", "", asm.BuiltinLookAtObject, 0, 21, 99)
	if actor.FacingDirection != 255 || actor.NextFacingDirection != 255 {
		t.Fatalf("unresolved target changed the actor's directions to %d/%d", actor.FacingDirection, actor.NextFacingDirection)
	}

	legacy.ClearScriptObjectCache_511E20()
	runClassicMapTargetBuiltin(t, host, "FaceTarget", "", asm.BuiltinLookAtObject, 0, 21, 22)
	if actor.FacingDirection != 127 || actor.NextFacingDirection != 127 {
		t.Fatalf("LookAtObject set %d/%d, want 127/127", actor.FacingDirection, actor.NextFacingDirection)
	}
	for id := int32(100); id < 115; id++ {
		legacy.CacheScriptObject_511D70(&server.Object{ScriptIDVal: id})
	}
	if legacy.FindCachedScriptObject_511C50(21) != nil || legacy.FindCachedScriptObject_511C50(22) != target {
		t.Fatal("LookAtObject did not promote the target after the actor")
	}
}
