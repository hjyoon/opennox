package opennox

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptContextUsesRawIDs(t *testing.T) {
	host := newClassicMapTargetTestServer(t)
	callerID, triggerID := uint32(0x87654321), uint32(42)
	caller := &server.Object{ScriptIDVal: int32(callerID), ObjFlags: object.FlagDestroyed}
	trigger := &server.Object{ScriptIDVal: int32(triggerID), ObjFlags: object.FlagDestroyed}
	liveTriggerAlias := &server.Object{ScriptIDVal: int32(triggerID)}
	host.Objs.List = &server.Object{ScriptIDVal: int32(callerID), ObjNext: liveTriggerAlias}
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	for _, tc := range []struct {
		slot asm.Builtin
		args []uint32
		want uint32
	}{
		{asm.BuiltinGetCaller, nil, callerID},
		{asm.BuiltinGetTrigger, nil, triggerID},
		{asm.BuiltinIsCaller, []uint32{callerID}, 1},
		{asm.BuiltinIsTrigger, []uint32{triggerID}, 1},
		{asm.BuiltinIsCaller, []uint32{triggerID}, 0},
		{asm.BuiltinIsTrigger, []uint32{callerID}, 0},
		{asm.BuiltinIsCaller, []uint32{0xffffffff}, 0},
		{asm.BuiltinIsTrigger, []uint32{0xfffffffe}, 0},
	} {
		program := classicBuiltinTestProgram("CallbackContext", "", tc.slot, 1, tc.args...)
		vm := &host.Server.NoxScriptVM
		if err := vm.ReadScript(bytes.NewReader(program)); err != nil {
			t.Fatal(err)
		}
		if err := vm.CallByIndex(0, caller, trigger); err != nil {
			t.Fatal(err)
		}
		if depth := vm.OperandStackDepth(); depth != 1 {
			t.Fatalf("builtin %d returned %d words, want 1", tc.slot, depth)
		}
		if got := vm.PopU32(); got != tc.want {
			t.Fatalf("builtin %d args %#x = %#08x, want %#08x", tc.slot, tc.args, got, tc.want)
		}
	}
}

func TestClassicScriptClearMessagesUsesPlayerSlot(t *testing.T) {
	host := newClassicMapTargetTestServer(t)
	unit := &server.Object{ScriptIDVal: 21, ObjClass: object.ClassPlayer,
		UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: &server.Player{PlayerInd: 7}})}
	prop := &server.Object{ScriptIDVal: 22, ObjNext: unit}
	host.Objs.List = prop
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)
	calls := 0
	host.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, mode int) int {
		if recipient != 7 || !bytes.Equal(packet, []byte{0xcb}) ||
			related != nil || remove != 1 || mode != server.ImportantPacketUnsequenced {
			t.Fatalf("message clear packet: recipient %d payload %x object %p remove %d mode %d",
				recipient, packet, related, remove, mode)
		}
		calls++
		return 1
	}

	runClassicMapTargetBuiltin(t, host, "ClearMissing", "", asm.BuiltinClearMessages, 0, 999)
	runClassicMapTargetBuiltin(t, host, "ClearProp", "", asm.BuiltinClearMessages, 0, 22)
	if calls != 0 {
		t.Fatalf("non-player handles sent %d packets", calls)
	}
	runClassicMapTargetBuiltin(t, host, "ClearPlayer", "", asm.BuiltinClearMessages, 0, 21)
	if calls != 1 {
		t.Fatalf("player handle sent %d packets, want 1", calls)
	}
}
