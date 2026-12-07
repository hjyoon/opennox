package opennox

import (
	"testing"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/server"
)

func TestClassicCreateObjectDistinguishesMissingWaypointAndType(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	const (
		pendingIndex   = 0x90000023
		publishedIndex = 0x90000024
		firstWord      = 0x86238d77
	)
	world.WPs.Pending = &server.Waypoint{Index: pendingIndex}
	world.WPs.List = &server.Waypoint{Index: publishedIndex}
	t.Cleanup(func() { world.WPs.List, world.WPs.Pending = nil, nil })

	for _, index := range []uint32{pendingIndex, 0xffffffff} {
		if got := runClassicMapTargetBuiltin(t, world, "Create", "ClassicUnknownType", asm.BuiltinCreateObject, 1, firstWord, 0, index); got != firstWord {
			t.Fatalf("waypoint %#x changed the preceding stack word to %#x", index, got)
		}
	}
	if got := runClassicMapTargetBuiltin(t, world, "Create", "ClassicUnknownType", asm.BuiltinCreateObject, 1, 0, publishedIndex); got != 0 {
		t.Fatalf("unknown type returned %#x at a published waypoint", got)
	}
}
