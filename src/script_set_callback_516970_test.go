package opennox

import (
	"testing"

	"github.com/opennox/noxscript/ns/asm"
	"github.com/opennox/noxscript/ns/v4"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicSetCallbackStoresRawIndexAndKeepsExecutionFlags(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	monster, update := scriptNSRoamFlagFixture515C80(t)
	const (
		handle        = 0x6907
		callbackIndex = 0x7ffffffe
	)
	monster.ScriptIDVal = handle
	world.Objs.List = monster
	t.Cleanup(func() {
		legacy.ClearScriptObjectCache_511E20()
		world.Objs.List = nil
	})
	update.ScriptEnemySighted = server.ScriptCallback{Flags: 0x82, Func: 12}
	update.ScriptLookingForEnemy = server.ScriptCallback{Flags: 0x15, Func: 23}

	runClassicMapTargetBuiltin(t, world, "SetCallback", "", asm.BuiltinSetCallback, 0, handle, uint32(ns.EventEnemySighted), callbackIndex)
	if update.ScriptEnemySighted != (server.ScriptCallback{Flags: 0x82, Func: callbackIndex}) {
		t.Fatalf("enemy sight callback = %+v", update.ScriptEnemySighted)
	}
	if update.ScriptLookingForEnemy != (server.ScriptCallback{Flags: 0x15, Func: 23}) {
		t.Fatalf("looking-for-enemy callback = %+v", update.ScriptLookingForEnemy)
	}
}
