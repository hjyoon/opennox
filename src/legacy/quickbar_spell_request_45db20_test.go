package legacy

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestQuickbarTrap45E040SendsThreeSlotsAndClearsPending(t *testing.T) {
	rowIndex := memmap.PtrUint8(0x5D4594, trapQuickbarSelectedRowOffset_6D43E0)
	oldRowIndex := *rowIndex
	*rowIndex = 2
	row := quickbarTrapSelectedRow()
	oldRow := *row
	pending := memmap.PtrUint32(0x5D4594, PendingQuickbarSpellOffset_6D4300)
	castFlags := memmap.PtrUint32(0x5D4594, pendingQuickbarCastFlagsOffset_6D4308)
	trapWord := memmap.PtrUint32(0x5D4594, quickbarTrapWordOffset_6D491C)
	trapByteAndNeighbors := memmap.PtrUint32(0x5D4594, quickbarTrapByteOffset_6D4924)
	oldPending, oldFlags, oldWord, oldBytes := *pending, *castFlags, *trapWord, *trapByteAndNeighbors
	oldCursor, oldSend := game2BookCursor, game2BookSend
	t.Cleanup(func() {
		*rowIndex, *row = oldRowIndex, oldRow
		*pending, *castFlags, *trapWord, *trapByteAndNeighbors = oldPending, oldFlags, oldWord, oldBytes
		game2BookCursor, game2BookSend = oldCursor, oldSend
	})

	*row = [5]quickbarSpellSlot{{actionID: 3}, {}, {actionID: 6}, {actionID: 7}, {actionID: 8}}
	wantPacket := []byte{0x79,
		3, 0, 0, 0,
		6, 0, 0, 0,
		34, 0, 0, 0,
		0, 0, 0, 0,
		0, 0, 0, 0,
		1,
	}
	for _, tc := range []struct {
		name    string
		blocked int32
		sends   int
	}{
		{name: "sent", sends: 1},
		{name: "blocked", blocked: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*pending, *castFlags, *trapWord, *trapByteAndNeighbors = 55, 0xa501, 47, 0x34333231
			sends := 0
			game2BookCursor = func() int32 {
				if *pending != 55 || *trapWord != 47 || *trapByteAndNeighbors != 0x34333200 {
					t.Fatalf("before send: queued spell=%d trap word=%d trap bytes=%#x", *pending, *trapWord, *trapByteAndNeighbors)
				}
				return tc.blocked
			}
			game2BookSend = func(packet []byte) int32 {
				sends++
				if !bytes.Equal(packet, wantPacket) {
					t.Errorf("packet = %x, want %x", packet, wantPacket)
				}
				return 1
			}

			Nox_client_buildTrap_45E040()

			if sends != tc.sends || *pending != 0 || *trapWord != 0 {
				t.Fatalf("after send: calls=%d queued spell=%d trap word=%d", sends, *pending, *trapWord)
			}
		})
	}
}

func TestPendingQuickbarSpell45DBB0ReadsLiveIDAtSend(t *testing.T) {
	pending := memmap.PtrUint32(0x5D4594, PendingQuickbarSpellOffset_6D4300)
	castFlags := memmap.PtrUint32(0x5D4594, pendingQuickbarCastFlagsOffset_6D4308)
	oldPending, oldFlags := *pending, *castFlags
	oldCursor, oldSend := game2BookCursor, game2BookSend
	t.Cleanup(func() {
		*pending, *castFlags = oldPending, oldFlags
		game2BookCursor, game2BookSend = oldCursor, oldSend
	})
	*pending, *castFlags = 11, 0xff02
	game2BookCursor = func() int32 {
		*pending, *castFlags = 0x89abcdef, 0
		return 0
	}
	var packet []byte
	game2BookSend = func(data []byte) int32 {
		packet = bytes.Clone(data)
		*pending = 12
		return 1
	}

	Nox_xxx_guiSpellTargetClickCheckSend_45DBB0()

	if len(packet) != 22 || packet[0] != 0x79 || binary.LittleEndian.Uint32(packet[1:5]) != 0x89abcdef || packet[21] != 2 {
		t.Fatalf("queued spell request = %x", packet)
	}
	if *pending != 0 {
		t.Fatalf("queued spell after send = %d, want 0", *pending)
	}
}
