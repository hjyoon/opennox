//go:build cgo

package legacy

import (
	"testing"
	"unsafe"
)

func TestQuestStagePacketsRetainNamesFlagsAndStorage(t *testing.T) {
	objectStatusTestServer(t, 2)
	setImportantRecipientMaskC(1 << 6)
	metadata := CurrentMapMetadata_974880()
	firstName, secondName := metadata[0x596:0x5B6], metadata[0x576:0x596]
	previousMetadata := *metadata
	oldStage, oldComplete := nox_game_getQuestStage_4E3CC0(), sub_51A950()
	t.Cleanup(func() {
		*metadata = previousMetadata
		nox_game_setQuestStage_4E3CD0(oldStage)
		sub_51A940(oldComplete)
	})
	copy(firstName, "0123456789ABCDEFGHIJKLMNOPQRSTUV")
	clear(secondName)
	copy(secondName, "QuestCave")
	nox_game_setQuestStage_4E3CD0(0x7123a456)
	sub_51A940(-1)
	if unsafe.Pointer(sub_4D6940()) != unsafe.Pointer(&firstName[0]) ||
		unsafe.Pointer(sub_4D6950()) != unsafe.Pointer(&secondName[0]) {
		t.Fatal("quest name exports lost their native storage addresses")
	}
	if got := sub_4D6880(6, -1); got != 1 {
		t.Fatalf("quest state report returned %d", got)
	}
	if got := nox_game_sendQuestStage_4D6960(6); got != 1 {
		t.Fatalf("quest stage report returned %d", got)
	}
	want := [69]byte{0xf0, 14, 0x56, 0xa4, 2}
	copy(want[5:36], firstName[:31])
	copy(want[37:69], "QuestCave")
	first, _ := importantNativeListC()
	checkObjectStatusPacket(t, first, 6, want[:], 1, 1)
	want[1], want[4] = 13, 3
	checkObjectStatusPacket(t, importantPacketNextC(first), 6, want[:], 1, 1)
}
