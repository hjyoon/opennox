package opennox

import (
	"bytes"
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/server"
)

func TestClassicTellStorySendsEmptyLabelWithLegacySoundLookup(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	npc, npcUpdate := scriptNSRoamFlagFixture515C80(t)
	npcUpdate.DialogFlags = byte(server.DialogNext)
	playerUpdate := &server.PlayerUpdateData{Player: &server.Player{PlayerInd: 7}}
	player := &server.Object{
		ObjClass:   object.ClassPlayer,
		ObjFlags:   object.FlagNoUpdate,
		UpdateData: unsafe.Pointer(playerUpdate),
	}

	var packets int
	world.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, mode int) int {
		packets++
		if recipient != 7 || related != nil || remove != 1 || mode != server.ImportantPacketUnsequenced || playerUpdate.DialogWith != npc {
			t.Fatalf("invalid dialog recipient, queue mode or active NPC")
		}
		if len(packet) != 135 || packet[0] != byte(netmsg.MSG_DIALOG) || packet[1] != 3 || packet[2] != 0 {
			t.Fatalf("invalid dialog packet %x", packet)
		}
		if voice := binary.LittleEndian.Uint32(packet[98:102]); voice != 0 {
			t.Fatalf("original C sound lookup should miss the non-ASCII name, got voice %d", voice)
		}
		if got := packet[134]; got != byte(server.DialogNext) {
			t.Fatalf("dialog mode %#x, want %#x", got, server.DialogNext)
		}
		return 1
	}

	source := classicBuiltinTestProgramWithStrings("RunDialog", []string{"WalKOnStone", ""}, asm.BuiltinTellStory, 0, 0, 1)
	vm := &world.Server.NoxScriptVM
	if err := vm.ReadScript(bytes.NewReader(source)); err != nil {
		t.Fatal(err)
	}
	if err := vm.CallByIndex(0, player, npc); err != nil {
		t.Fatal(err)
	}
	if packets != 1 || vm.OperandStackDepth() != 0 {
		t.Fatalf("got %d packets and %d leftover words", packets, vm.OperandStackDepth())
	}
}
