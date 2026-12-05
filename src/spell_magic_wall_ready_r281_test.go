package opennox

import (
	"bytes"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// These are actual spellWall/QueueUnsequencedImportantPacket_4E5420 calls with a synthetic external
// sender. They do not run a socket, C important-packet service, map, or client.
type magicWallPacketR281 struct {
	recipient int
	payload   []byte
	related   *server.Object
	remove    int
	sequence  int
}

func magicWallPlayerBytesR281(pl *server.Player) []byte {
	return append([]byte(nil), unsafe.Slice((*byte)(unsafe.Pointer(pl)), int(unsafe.Sizeof(*pl)))...)
}

func magicWallReadyPlayerR281(t *testing.T, index byte, flags uint32, oldByte byte) *server.Player {
	t.Helper()
	pl, free := alloc.NewHigh(server.Player{})
	original := magicWallPlayerBytesR281(pl)
	t.Cleanup(free)
	t.Cleanup(func() {
		copy(unsafe.Slice((*byte)(unsafe.Pointer(pl)), int(unsafe.Sizeof(*pl))), original)
	})
	// alloc.New's argument supplies the type, not the initializer.
	*pl = server.Player{PlayerInd: index, StatusFlags: flags}
	if unsafe.Sizeof(uintptr(0)) == 8 {
		if unsafe.Offsetof(server.Player{}.StatusFlags) != 4976 ||
			unsafe.Offsetof(server.Player{}.Armor)+unsafe.Sizeof(server.EquipmentData{}) != 3680 ||
			unsafe.Pointer(&pl.Armor[1].AppearanceBit) != unsafe.Add(unsafe.Pointer(pl), 3680) {
			t.Fatal("native Player status/old-offset control layout differs")
		}
		// Only a C-owned record is poisoned. The typed scalar also proves this
		// fixture does not fabricate a Go pointer in a scanned Player object.
		pl.Armor[1].AppearanceBit = uint32(oldByte)
		if *(*byte)(unsafe.Add(unsafe.Pointer(pl), 3680)) != oldByte || pl.StatusFlags != flags {
			t.Fatal("legacy-offset byte and native status were not independently initialized")
		}
	} else if unsafe.Sizeof(uintptr(0)) == 4 {
		if unsafe.Offsetof(server.Player{}.StatusFlags) != 3680 {
			t.Fatal("PE32 Player status layout differs")
		}
		// The two addresses alias on32. Do not poison the actual status field;
		// these cases retain the same named-field control expectations.
	} else {
		t.Fatal("unsupported Player pointer width")
	}
	return pl
}

func magicWallSenderR281(result int, afterSend func()) (*spellWall, *[]magicWallPacketR281) {
	var packets []magicWallPacketR281
	native := &server.Server{
		NetSendPacketXxx: func(recipient int, payload []byte, related *server.Object, remove, sequence int) int {
			packets = append(packets, magicWallPacketR281{
				recipient: recipient,
				payload:   append([]byte(nil), payload...),
				related:   related,
				remove:    remove,
				sequence:  sequence,
			})
			if afterSend != nil {
				afterSend()
			}
			return result
		},
	}
	return &spellWall{s: &Server{Server: native}}, &packets
}

func TestMagicWallPlayerReadyNativeLayoutR281(t *testing.T) {
	for _, tc := range []struct {
		name    string
		flags   uint32
		oldByte byte
		sends   bool
	}{
		{"ready-versus-clear-old-offset", 0x10, 0, true},
		{"unready-versus-set-old-offset", 0, 0x10, false},
		{"upper-bits-only-versus-set-old-offset", 0x80010000, 0x10, false},
		{"ready-and-upper-bits-versus-clear-old-offset", 0x80010010, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pl := magicWallReadyPlayerR281(t, 3, tc.flags, tc.oldByte)
			before := magicWallPlayerBytesR281(pl)
			wl := &server.Wall{TileIndex: 0x91, Direction: 0xa2, Variation: 0xb3, GridX: 0xc4, GridY: 0xd5}
			oldWall := *wl
			mw := &server.MagicWall{Wall: wl, ReplicatedPlayers: 0x80000000}
			sp, packets := magicWallSenderR281(1, nil)
			sp.activeMagicWalls_75396C = mw
			sp.replicateMagicWallsToPlayer_4FF7B0(pl)
			wantBits := uint32(0x80000000)
			if tc.sends {
				want := []magicWallPacketR281{{recipient: 3, payload: []byte{61, 0x91, 0xa2, 0xb3, 0xc4, 0xd5}, remove: 1, sequence: 0}}
				if !reflect.DeepEqual(*packets, want) {
					t.Errorf("actual helper/forwarder sends = %+v, want %+v", *packets, want)
				}
				wantBits |= 8
			} else if len(*packets) != 0 {
				t.Errorf("unready helper sent %+v", *packets)
			}
			if mw.ReplicatedPlayers != wantBits {
				t.Errorf("delivery bits = %#x, want %#x", mw.ReplicatedPlayers, wantBits)
			}
			if *wl != oldWall || !bytes.Equal(magicWallPlayerBytesR281(pl), before) {
				t.Fatal("wall payload source or full native Player record changed")
			}
		})
	}
}

func TestMagicWallRemotePayloadHostAndDedupR281(t *testing.T) {
	t.Run("host-is-excluded-before-wall-read", func(t *testing.T) {
		pl := magicWallReadyPlayerR281(t, 31, 0x10, 0x10)
		before := magicWallPlayerBytesR281(pl)
		mw := &server.MagicWall{ReplicatedPlayers: 0x12345678}
		sp, packets := magicWallSenderR281(1, nil)
		sp.activeMagicWalls_75396C = mw // Wall is deliberately nil: host exclusion precedes use.
		sp.replicateMagicWallsToPlayer_4FF7B0(pl)
		if len(*packets) != 0 || mw.ReplicatedPlayers != 0x12345678 || !bytes.Equal(magicWallPlayerBytesR281(pl), before) {
			t.Fatal("host exclusion changed sends, wall mask, or native Player")
		}
	})
	t.Run("empty-list-is-inert", func(t *testing.T) {
		pl := magicWallReadyPlayerR281(t, 3, 0x10, 0x10)
		before := magicWallPlayerBytesR281(pl)
		sp, packets := magicWallSenderR281(1, nil)
		sp.replicateMagicWallsToPlayer_4FF7B0(pl)
		if len(*packets) != 0 || !bytes.Equal(magicWallPlayerBytesR281(pl), before) {
			t.Fatal("empty list changed sends or native Player")
		}
	})
	t.Run("ordered-payload-dedup-and-failed-send-publication", func(t *testing.T) {
		pl := magicWallReadyPlayerR281(t, 3, 0x10, 0x10)
		before := magicWallPlayerBytesR281(pl)
		first := &server.MagicWall{Wall: &server.Wall{TileIndex: 0x11, Direction: 0x22, Variation: 0x33, GridX: 0x44, GridY: 0x55}, ReplicatedPlayers: 1}
		seen := &server.MagicWall{ReplicatedPlayers: 8} // Nil Wall must remain unread.
		last := &server.MagicWall{Wall: &server.Wall{TileIndex: 0x66, Direction: 0x77, Variation: 0x88, GridX: 0x99, GridY: 0xaa}, ReplicatedPlayers: 4}
		first.Next, seen.Next = seen, last
		sp, packets := magicWallSenderR281(0, nil)
		sp.activeMagicWalls_75396C = first
		sp.replicateMagicWallsToPlayer_4FF7B0(pl)
		want := []magicWallPacketR281{
			{recipient: 3, payload: []byte{61, 0x11, 0x22, 0x33, 0x44, 0x55}, remove: 1, sequence: 0},
			{recipient: 3, payload: []byte{61, 0x66, 0x77, 0x88, 0x99, 0xaa}, remove: 1, sequence: 0},
		}
		if !reflect.DeepEqual(*packets, want) || first.ReplicatedPlayers != 9 || seen.ReplicatedPlayers != 8 || last.ReplicatedPlayers != 12 {
			t.Fatalf("ordered send/mask contract differs: packets=%+v masks=%#x,%#x,%#x", *packets, first.ReplicatedPlayers, seen.ReplicatedPlayers, last.ReplicatedPlayers)
		}
		sp.replicateMagicWallsToPlayer_4FF7B0(pl)
		if !reflect.DeepEqual(*packets, want) || first.ReplicatedPlayers != 9 || seen.ReplicatedPlayers != 8 || last.ReplicatedPlayers != 12 || !bytes.Equal(magicWallPlayerBytesR281(pl), before) {
			t.Fatal("repeat delivery was not deduped or native Player changed")
		}
	})
}

func TestMagicWallReadyReadRemainsLiveR281(t *testing.T) {
	pl := magicWallReadyPlayerR281(t, 3, 0x10, 0x10)
	before := magicWallPlayerBytesR281(pl)
	first := &server.MagicWall{Wall: &server.Wall{TileIndex: 1, Direction: 2, Variation: 3, GridX: 4, GridY: 5}, ReplicatedPlayers: 1}
	last := &server.MagicWall{Wall: &server.Wall{TileIndex: 6, Direction: 7, Variation: 8, GridX: 9, GridY: 10}, ReplicatedPlayers: 2}
	first.Next = last
	calls := 0
	sp, packets := magicWallSenderR281(1, func() {
		calls++
		if calls == 1 {
			pl.StatusFlags = 0
		}
	})
	sp.activeMagicWalls_75396C = first
	sp.replicateMagicWallsToPlayer_4FF7B0(pl)
	want := []magicWallPacketR281{{recipient: 3, payload: []byte{61, 1, 2, 3, 4, 5}, remove: 1, sequence: 0}}
	if calls != 1 || !reflect.DeepEqual(*packets, want) || first.ReplicatedPlayers != 9 || last.ReplicatedPlayers != 2 {
		t.Errorf("live readiness reload differs: calls=%d packets=%+v masks=%#x,%#x", calls, *packets, first.ReplicatedPlayers, last.ReplicatedPlayers)
	}
	status := int(unsafe.Offsetof(server.Player{}.StatusFlags))
	wantPlayer := append([]byte(nil), before...)
	clear(wantPlayer[status : status+4])
	if !bytes.Equal(magicWallPlayerBytesR281(pl), wantPlayer) {
		t.Fatal("sender callback changed Player bytes beyond the declared status mutation")
	}
}
