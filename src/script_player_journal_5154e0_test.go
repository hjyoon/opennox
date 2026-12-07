package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func newClassicJournalScriptWorld(t *testing.T) (*Server, [2]*server.Object, [2]*server.Player) {
	t.Helper()
	world := scriptNSRoamFlagServer515C80(t)
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)
	world.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int { return 1 }
	var players [2]*server.Player
	var units [2]*server.Object
	for i, slot := range []ntype.PlayerInd{4, 9} {
		player := world.Players.ByIndRaw(slot)
		update := &server.PlayerUpdateData{Player: player}
		unit := &server.Object{ObjClass: object.ClassPlayer, ScriptIDVal: int32(21 + i), UpdateData: unsafe.Pointer(update)}
		player.Active, player.PlayerUnit, player.PlayerInd = 1, unit, byte(slot)
		players[i], units[i] = player, unit
		t.Cleanup(func() {
			for player.Journal != nil {
				server.JournalEntryRemove427590(player, alloc.GoStringS(player.Journal.MessageKeyBuf[:]))
			}
		})
	}
	units[0].ObjNext = units[1]
	world.Objs.List = units[0]
	return world, units, players
}

func TestClassicJournalRejectsUnresolvedRecipients(t *testing.T) {
	const message = "FirstQuest"
	for _, test := range []struct {
		name    string
		builtin asm.Builtin
		seed    bool
		args    []uint32
	}{
		{"add", asm.BuiltinJournalEntry, false, []uint32{987, 0, 2}},
		{"edit", asm.BuiltinJournalEdit, true, []uint32{987, 0, 4}},
		{"delete", asm.BuiltinJournalDelete, true, []uint32{987, 0}},
	} {
		t.Run(test.name, func(t *testing.T) {
			world, _, players := newClassicJournalScriptWorld(t)
			if test.seed {
				for _, player := range players {
					server.JournalEntryAdd427490(player, message, 1)
				}
			}
			runClassicMapTargetBuiltin(t, world, "UnresolvedJournalRecipient", message, test.builtin, 0, test.args...)
			for _, player := range players {
				entry := player.Journal
				if test.seed {
					if entry == nil || entry.EntryType != 1 || entry.Next != nil {
						t.Errorf("unresolved %s changed the existing journal of slot %d", test.name, player.PlayerInd)
					}
				} else if entry != nil {
					t.Errorf("unresolved add created an entry for slot %d", player.PlayerInd)
				}
			}
		})
	}
}

func TestClassicJournalZeroRecipientBroadcasts(t *testing.T) {
	world, _, players := newClassicJournalScriptWorld(t)
	const message = "BroadcastQuest"
	runClassicMapTargetBuiltin(t, world, "BroadcastEntry", message, asm.BuiltinJournalEntry, 0, 0, 0, 2)
	for _, player := range players {
		if entry := player.Journal; entry == nil || entry.EntryType != 2 || alloc.GoStringS(entry.MessageKeyBuf[:]) != message {
			t.Fatalf("slot %d did not receive the broadcast entry", player.PlayerInd)
		}
	}
	runClassicMapTargetBuiltin(t, world, "EditEntry", message, asm.BuiltinJournalEdit, 0, 21, 0, 4)
	if players[0].Journal.EntryType != 4 || players[1].Journal.EntryType != 2 {
		t.Fatal("single-recipient edit reached the wrong journal")
	}
	runClassicMapTargetBuiltin(t, world, "DeleteEntries", message, asm.BuiltinJournalDelete, 0, 0, 0)
	for _, player := range players {
		if player.Journal != nil {
			t.Fatalf("slot %d retained the broadcast entry", player.PlayerInd)
		}
	}
}

func TestClassicJournalBroadcastUsesLivePlayerSlots(t *testing.T) {
	world, _, players := newClassicJournalScriptWorld(t)
	world.NetSendPacketXxx = func(recipient int, _ []byte, _ *server.Object, _, _ int) int {
		if recipient == int(players[0].PlayerInd) {
			players[1].Active = 0
		}
		return 1
	}
	runClassicMapTargetBuiltin(t, world, "LiveJournalRecipients", "LiveQuest", asm.BuiltinJournalEntry, 0, 0, 0, 2)
	if players[0].Journal == nil || players[1].Journal != nil {
		t.Fatal("broadcast did not use the live player list after sending the first entry")
	}
}
