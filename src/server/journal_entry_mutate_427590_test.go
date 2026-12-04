package server

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func journalMutationTestPlayer427590(t *testing.T, index byte) (*Object, *Player) {
	t.Helper()
	unit, player := journalTestPlayer427500(t, index)
	t.Cleanup(func() {
		for entry := player.Journal; entry != nil; {
			next := entry.Next
			alloc.Free(entry)
			entry = next
		}
		player.Journal = nil
	})
	return unit, player
}

func TestJournalEntryRemove427630Links(t *testing.T) {
	unit, player := journalMutationTestPlayer427590(t, HostPlayerIndex)
	s := new(Server)
	tail := s.JournalEntryAdd427500(unit, "tail", 1)
	middle := s.JournalEntryAdd427500(unit, "middle", 2)
	head := s.JournalEntryAdd427500(unit, "head", 4)
	if tail == nil || middle == nil || head == nil {
		t.Fatal("journal setup failed")
	}

	if !s.JournalEntryRemove427630(unit, "middle") {
		t.Fatal("middle entry was not removed")
	}
	if player.Journal != head || head.Prev != nil || head.Next != tail || tail.Prev != head || tail.Next != nil {
		t.Fatal("middle removal did not preserve the native doubly linked list")
	}
	if !s.JournalEntryRemove427630(unit, "head") {
		t.Fatal("head entry was not removed")
	}
	if player.Journal != tail || tail.Prev != nil || tail.Next != nil {
		t.Fatal("head removal did not publish and normalize the new head")
	}
	if !s.JournalEntryRemove427630(unit, "tail") || player.Journal != nil {
		t.Fatal("tail removal did not empty the journal")
	}
}

func TestJournalEntryRemove427630FirstExactCStringMatch(t *testing.T) {
	unit, player := journalMutationTestPlayer427590(t, HostPlayerIndex)
	s := new(Server)
	caseEntry := s.JournalEntryAdd427500(unit, "Case", 1)
	older := s.JournalEntryAdd427500(unit, "duplicate", 2)
	newer := s.JournalEntryAdd427500(unit, "duplicate", 4)
	if caseEntry == nil || older == nil || newer == nil {
		t.Fatal("journal setup failed")
	}

	if !s.JournalEntryRemove427630(unit, "duplicate") {
		t.Fatal("duplicate entry was not removed")
	}
	if player.Journal != older || older.Prev != nil || older.Next != caseEntry || caseEntry.Prev != older {
		t.Fatal("removal did not stop at the first matching entry")
	}
	if s.JournalEntryRemove427630(unit, "case") {
		t.Fatal("journal matching must remain case-sensitive")
	}
	if player.Journal != older {
		t.Fatal("a failed match changed the journal head")
	}

	nulEntry := s.JournalEntryAdd427500(unit, "prefix\x00ignored", 8)
	if nulEntry == nil || !s.JournalEntryRemove427630(unit, "prefix\x00different") {
		t.Fatal("journal matching did not preserve C-string termination semantics")
	}
}

func TestJournalEntryUpdate427720FirstExactMatch(t *testing.T) {
	older := &PlayerJournal{EntryType: 1}
	newer := &PlayerJournal{EntryType: 2, Next: older}
	copy(older.MessageKeyBuf[:], "quest")
	copy(newer.MessageKeyBuf[:], "quest")
	older.Prev = newer
	player := &Player{PlayerInd: HostPlayerIndex, Journal: newer}
	update := &PlayerUpdateData{Player: player}
	unit := &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
	player.PlayerUnit = unit
	if unsafe.Sizeof(uintptr(0)) > 4 {
		for name, pointer := range map[string]unsafe.Pointer{
			"unit":   unsafe.Pointer(unit),
			"update": unsafe.Pointer(update),
			"player": unsafe.Pointer(player),
			"older":  unsafe.Pointer(older),
			"newer":  unsafe.Pointer(newer),
		} {
			if uintptr(pointer) <= uintptr(^uint32(0)) {
				t.Fatalf("%s pointer %#x did not exercise the native-width path", name, uintptr(pointer))
			}
		}
	}
	s := new(Server)

	got := s.JournalEntryUpdate427720(unit, "quest", 0x1234)
	if got != newer || newer.EntryType != 0x1234 || older.EntryType != 1 {
		t.Fatalf("first-match update = %p/%#x/%#x, want newer/0x1234/0x1", got, newer.EntryType, older.EntryType)
	}
	if got := s.JournalEntryUpdate427720(unit, "Quest", 7); got != nil {
		t.Fatalf("case-mismatched update returned %p", got)
	}
	if player.Journal != newer || newer.Next != older || older.Prev != newer {
		t.Fatal("journal update changed list links")
	}
}

func TestJournalEntryMutationRemotePackets(t *testing.T) {
	unit, _ := journalMutationTestPlayer427590(t, 7)
	setup := new(Server)
	entry := setup.JournalEntryAdd427500(unit, "War01AFirstQuest", 1)
	if entry == nil {
		t.Fatal("journal setup failed")
	}

	type sentPacket struct {
		recipient int
		remove    int
		sequence  int
		data      []byte
	}
	var packets []sentPacket
	s := &Server{NetSendPacketXxx: func(recipient int, packet []byte, _ *Object, remove, sequence int) int {
		packets = append(packets, sentPacket{
			recipient: recipient,
			remove:    remove,
			sequence:  sequence,
			data:      append([]byte(nil), packet...),
		})
		return 1
	}}
	if got := s.JournalEntryUpdate427720(unit, "War01AFirstQuest", 0x1234); got != entry {
		t.Fatalf("updated entry = %p, want %p", got, entry)
	}
	if !s.JournalEntryRemove427630(unit, "War01AFirstQuest") {
		t.Fatal("updated entry was not removed")
	}
	if len(packets) != 2 {
		t.Fatalf("sent %d packets, want 2", len(packets))
	}
	for i, packet := range packets {
		if packet.recipient != 7 || packet.remove != 1 || packet.sequence != 0 || len(packet.data) != 68 {
			t.Fatalf("packet %d metadata = %d/%d/%d/%d", i, packet.recipient, packet.remove, packet.sequence, len(packet.data))
		}
		if packet.data[0] != 0xd5 || string(bytes.TrimRight(packet.data[2:66], "\x00")) != "War01AFirstQuest" {
			t.Fatalf("packet %d payload = %v", i, packet.data)
		}
	}
	if packets[0].data[1] != 3 || packets[0].data[66] != 0x34 || packets[0].data[67] != 0x12 {
		t.Fatalf("update packet = %v", packets[0].data)
	}
	if packets[1].data[1] != 2 {
		t.Fatalf("remove packet = %v", packets[1].data)
	}
}

func TestJournalEntryMutationHostDoesNotSend(t *testing.T) {
	unit, _ := journalMutationTestPlayer427590(t, HostPlayerIndex)
	setup := new(Server)
	if setup.JournalEntryAdd427500(unit, "local", 2) == nil {
		t.Fatal("journal setup failed")
	}
	s := &Server{NetSendPacketXxx: func(int, []byte, *Object, int, int) int {
		t.Fatal("host journal mutation sent a network packet")
		return 0
	}}
	if s.JournalEntryUpdate427720(unit, "local", 4) == nil {
		t.Fatal("host journal entry was not updated")
	}
	if !s.JournalEntryRemove427630(unit, "local") {
		t.Fatal("host journal entry was not removed")
	}
}

func TestJournalBroadcast427680427770UsesLivePlayers(t *testing.T) {
	for _, name := range []string{"remove", "update"} {
		t.Run(name, func(t *testing.T) {
			s := new(Server)
			s.Players.list = make([]Player, HostPlayerIndex+1)
			for _, index := range []byte{0, 1, 2, HostPlayerIndex} {
				player := &s.Players.list[index]
				player.Active = 1
				player.PlayerInd = index
				update := &PlayerUpdateData{Player: player}
				player.PlayerUnit = &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
				if s.JournalEntryAdd427500(player.PlayerUnit, "quest", 7) == nil {
					t.Fatalf("journal setup for player %d failed", index)
				}
				t.Cleanup(func() {
					if player.Journal != nil {
						alloc.Free(player.Journal)
						player.Journal = nil
					}
				})
			}
			s.Players.list[2].Active = 0

			var recipients []int
			s.NetSendPacketXxx = func(recipient int, _ []byte, _ *Object, _, _ int) int {
				recipients = append(recipients, recipient)
				if recipient == 0 {
					s.Players.list[1].Active = 0
					s.Players.list[2].Active = 1
				}
				return 1
			}
			redraws := 0
			if name == "remove" {
				s.JournalEntryRemoveAll427680("quest", func() {
					redraws++
					if s.Players.list[HostPlayerIndex].Journal != nil {
						t.Fatal("host was redrawn before its journal changed")
					}
				})
				if redraws != 1 {
					t.Fatalf("host redraws = %d, want 1", redraws)
				}
			} else {
				s.JournalEntryUpdateAll427770("quest", 0x8123)
			}
			if len(recipients) != 2 || recipients[0] != 0 || recipients[1] != 2 {
				t.Fatalf("broadcast recipients = %v, want [0 2]", recipients)
			}
			if entry := s.Players.list[1].Journal; entry == nil || entry.EntryType != 7 {
				t.Fatal("broadcast changed the journal of a player deactivated during the call")
			}
			for _, index := range []byte{0, 2, HostPlayerIndex} {
				entry := s.Players.list[index].Journal
				if name == "remove" && entry != nil || name == "update" && (entry == nil || entry.EntryType != 0x8123) {
					t.Fatalf("player %d journal after %s = %+v", index, name, entry)
				}
			}
		})
	}
}

func TestJournalEntryMutationRejectsInvalidUnits(t *testing.T) {
	s := new(Server)
	if s.JournalEntryRemove427630(nil, "entry") || s.JournalEntryUpdate427720(nil, "entry", 1) != nil {
		t.Fatal("nil unit was accepted")
	}
	nonPlayer, freeNonPlayer := alloc.NewHigh(Object{})
	t.Cleanup(freeNonPlayer)
	nonPlayer.ObjClass = object.ClassMonster
	if s.JournalEntryRemove427630(nonPlayer, "entry") || s.JournalEntryUpdate427720(nonPlayer, "entry", 1) != nil {
		t.Fatal("non-player unit was accepted")
	}
	playerUnit, freePlayerUnit := alloc.NewHigh(Object{})
	t.Cleanup(freePlayerUnit)
	playerUnit.ObjClass = object.ClassPlayer
	if s.JournalEntryRemove427630(playerUnit, "entry") || s.JournalEntryUpdate427720(playerUnit, "entry", 1) != nil {
		t.Fatal("player without update data was accepted")
	}
}

func TestJournalEntriesRemoveByMask4277B0PreservesLinks(t *testing.T) {
	unit, player := journalMutationTestPlayer427590(t, HostPlayerIndex)
	s := new(Server)
	tail := s.JournalEntryAdd427500(unit, "tail", 1)
	s.JournalEntryAdd427500(unit, "middle", 2)
	s.JournalEntryAdd427500(unit, "upper", 4)
	head := s.JournalEntryAdd427500(unit, "head", 8)
	if tail == nil || head == nil {
		t.Fatal("journal setup failed")
	}

	if got := JournalEntriesRemoveByMask4277B0(unit, 0x6); got != 0 {
		t.Fatalf("mask removal returned %d, want 0", got)
	}
	if player.Journal != head || head.Prev != nil || head.Next != tail || tail.Prev != head || tail.Next != nil {
		t.Fatal("mask removal did not preserve remaining native-width links")
	}
	if got := JournalEntriesRemoveByMask4277B0(nil, 0xffff); got != 0 {
		t.Fatalf("nil-unit mask removal returned %d", got)
	}
}
