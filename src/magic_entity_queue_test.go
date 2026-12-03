package opennox

import (
	"encoding/binary"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestDecodeTrySpellPacket(t *testing.T) {
	wantSpells := [5]int32{1, 0, 0x12345678, -1, 136}
	data := make([]byte, server.NetworkTrySpellPacketSize51BAD0+3)
	data[0] = byte(netmsg.MSG_TRY_SPELL)
	for i, sp := range wantSpells {
		binary.LittleEndian.PutUint32(data[1+4*i:], uint32(sp))
	}
	data[21] = 0xa5
	copy(data[22:], []byte{0xde, 0xad, 0xbe})

	spells, targetMode, ok := server.DecodeTrySpellPacket51BAD0(data)
	if !ok {
		t.Fatal("decodeTrySpellPacket rejected a complete packet")
	}
	if spells != wantSpells || targetMode != 0xa5 {
		t.Fatalf("decoded packet = (%v, %#x), want (%v, %#x)", spells, targetMode, wantSpells, byte(0xa5))
	}
}

func TestDecodeTrySpellPacketRejectsIncompleteOrWrongOpcode(t *testing.T) {
	data := make([]byte, server.NetworkTrySpellPacketSize51BAD0)
	data[0] = byte(netmsg.MSG_TRY_SPELL)
	for n := 0; n < server.NetworkTrySpellPacketSize51BAD0; n++ {
		if _, _, ok := server.DecodeTrySpellPacket51BAD0(data[:n]); ok {
			t.Fatalf("decodeTrySpellPacket accepted %d-byte packet", n)
		}
	}
	data[0] = byte(netmsg.MSG_TRY_ABILITY)
	if _, _, ok := server.DecodeTrySpellPacket51BAD0(data); ok {
		t.Fatal("decodeTrySpellPacket accepted the wrong opcode")
	}
}

func TestMagicEntityNextSpellBounds(t *testing.T) {
	it := &server.MagicEntityClass{SpellIDs: [5]int32{10, 20, 30, 40, 50}}
	for i, want := range []int32{20, 30, 40, 50, 0} {
		it.SpellIndex = uint8(i)
		if got := magicEntityNextSpell(it); got != want {
			t.Fatalf("next spell at %d = %d, want %d", i, got, want)
		}
	}
	it.SpellIndex = 0xff
	if got := magicEntityNextSpell(it); got != 0 {
		t.Fatalf("next spell for invalid index = %d, want 0", got)
	}
}

func TestMagicEntityUnlinkPreservesNativeLinks(t *testing.T) {
	if spellGestureQueueHead_75391C != nil || spellGesturePool_753918.Class != nil {
		t.Fatal("magic-entity queue unexpectedly initialized before test")
	}
	spellGesturePool_753918 = alloc.NewClassTHigh("magicEntityClassTest", server.MagicEntityClass{}, 3)
	t.Cleanup(func() {
		spellGestureQueueHead_75391C = nil
		spellGesturePool_753918.Free()
		spellGesturePool_753918 = alloc.ClassT[server.MagicEntityClass]{}
	})

	first := spellGesturePool_753918.NewObject()
	middle := spellGesturePool_753918.NewObject()
	last := spellGesturePool_753918.NewObject()
	first.Next = middle
	middle.Prev = first
	middle.Next = last
	last.Prev = middle
	spellGestureQueueHead_75391C = first

	if got := magicEntityUnlink(middle); got != last {
		t.Fatalf("unlink middle returned %p, want %p", got, last)
	}
	if spellGestureQueueHead_75391C != first || first.Next != last || last.Prev != first {
		t.Fatalf("middle unlink links = head %p, first.next %p, last.prev %p", spellGestureQueueHead_75391C, first.Next, last.Prev)
	}

	if got := magicEntityUnlink(first); got != last {
		t.Fatalf("unlink head returned %p, want %p", got, last)
	}
	if spellGestureQueueHead_75391C != last || last.Prev != nil {
		t.Fatalf("head unlink links = head %p, last.prev %p", spellGestureQueueHead_75391C, last.Prev)
	}

	if got := magicEntityUnlink(last); got != nil || spellGestureQueueHead_75391C != nil {
		t.Fatalf("unlink tail = next %p, head %p; want nil, nil", got, spellGestureQueueHead_75391C)
	}
}
