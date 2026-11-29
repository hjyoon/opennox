package legacy

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerQuestKeysClientReadNativeBytesAndDoesNotWrite(t *testing.T) {
	if got := Nox_client_playerQuestKeysReceived(nil); got != [2]byte{} {
		t.Fatalf("nil client player=%v", got)
	}
	player, free := alloc.NewHigh(server.Player{})
	t.Cleanup(free)
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(player)) <= math.MaxUint32 {
		t.Fatal("client player fixture must exceed 4 GiB")
	}
	// Locate all three protocol words following the native Ankh references.
	tailOffset := unsafe.Offsetof(server.Player{}.QuestAnkhs) + unsafe.Sizeof(player.QuestAnkhs)
	if tailOffset != unsafe.Offsetof(server.Player{}.QuestClientRank) || tailOffset+8 != unsafe.Offsetof(server.Player{}.QuestClientKeys) {
		t.Fatal("native player tail layout changed")
	}
	raw := unsafe.Slice((*byte)(unsafe.Pointer(player)), int(unsafe.Sizeof(*player)))
	tail := raw[int(tailOffset) : int(tailOffset)+12]
	binary.LittleEndian.PutUint32(tail, 0x11223344)
	binary.LittleEndian.PutUint32(tail[4:], 0x55667788)
	before := make([]byte, len(raw))
	for silver := 0; silver < 256; silver++ {
		for gold := 0; gold < 256; gold++ {
			binary.LittleEndian.PutUint32(tail[8:], 0xaabb0000|uint32(gold)<<8|uint32(silver))
			copy(before, raw)
			if got := Nox_client_playerQuestKeysReceived(player); got != [2]byte{byte(silver), byte(gold)} {
				t.Fatalf("client tail=%x received=%v want=%d/%d", tail, got, silver, gold)
			}
			if !bytes.Equal(raw, before) {
				t.Fatal("client key reader changed the player record")
			}
		}
	}
}

func TestPlayerQuestKeysClientStoreOneKeyByte(t *testing.T) {
	player := server.Player{QuestClientKeys: 0xfedcba98}
	setPlayerQuestKeyReceived(&player, 22, 0x76)
	if player.QuestClientKeys != 0xfedcba76 {
		t.Fatalf("silver report wrote %#08x", player.QuestClientKeys)
	}
	setPlayerQuestKeyReceived(&player, 23, 0x54)
	if player.QuestClientKeys != 0xfedc5476 {
		t.Fatalf("gold report wrote %#08x", player.QuestClientKeys)
	}
}
