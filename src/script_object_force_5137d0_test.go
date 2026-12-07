package opennox

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptObjectForceUsesOriginalOffsetAndRounding(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)
	unit := &server.Object{ScriptIDVal: 21, WorldPosition: types.Ptf(10, 20)}
	world.Objs.List = unit
	runClassicMapTargetBuiltin(t, world, "Push%Map%3%0", "", asm.BuiltinPushObject, 0,
		21, math.Float32bits(12), math.Float32bits(9), math.Float32bits(20))
	if got := unit.MovementForce; got != types.Ptf(12, 0) {
		t.Errorf("PushObject offset result = %v, want original (12, 0)", got)
	}
	unit.MovementForce = types.Ptf(1, 0)
	runClassicMapTargetBuiltin(t, world, "Push", "", asm.BuiltinPushObjectTo, 0, 21, 0x33c00000, 0)
	if got := math.Float32bits(unit.MovementForce.X); got != 0x3f800000 {
		t.Errorf("PushObjectTo precision result = %#x, want original 0x3f800000", got)
	}
}
