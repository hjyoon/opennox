package opennox

import (
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestPreparePlayerDeparture4DE530ClearsPendingSavesWithoutActiveSlot(t *testing.T) {
	s := NewServer(nil, nil, strman.New())
	t.Cleanup(s.Server.Close)
	previousServer := noxServer
	noxServer = s
	t.Cleanup(func() { noxServer = previousServer })

	transferMask := memmap.PtrUint32(0x5D4594, pendingCharacterSaveTransfersOffset_6552F8)
	questSaveMask := memmap.PtrUint32(0x5D4594, legacy.QuestDisconnectAfterSaveOffset_7504E0)
	previousTransfers, previousQuestSaves := *transferMask, *questSaveMask
	t.Cleanup(func() {
		*transferMask, *questSaveMask = previousTransfers, previousQuestSaves
	})
	const departing = server.HostPlayerIndex
	const retainedMask = uint32(1 << 3)
	*transferMask, *questSaveMask = retainedMask|1<<departing, retainedMask|1<<departing

	s.preparePlayerDeparture_4DE530(departing, server.PlayerDisconnectNormal)

	if *transferMask != retainedMask || *questSaveMask != retainedMask {
		t.Fatalf("pending saves after departure = %#x/%#x, want %#x", *transferMask, *questSaveMask, retainedMask)
	}
}
