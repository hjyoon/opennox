package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptGoldKeepsOpenNoxPileEditing(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	gold := &server.GoldInitData{Amount: 100}
	world.Objs.List = &server.Object{
		ScriptIDVal: 21,
		Init:        legacy.Get_nox_xxx_unitInitGold_4F04B0(),
		InitData:    unsafe.Pointer(gold),
	}
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	runClassicMapTargetBuiltin(t, world, "AdjustGoldPile", "", asm.BuiltinChangeGold, 0, 21, 0xffffffec)
	if got := runClassicMapTargetBuiltin(t, world, "ReadGoldPile", "", asm.BuiltinGetGold, 1, 21); got != 80 || gold.Amount != 80 {
		t.Fatalf("gold pile result = %d and stored amount = %d, want 80", got, gold.Amount)
	}
}
