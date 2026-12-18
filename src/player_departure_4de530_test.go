package opennox

import (
	"os"
	"path/filepath"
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

	transferMask := memmap.PtrUint32(0x5D4594, legacy.PendingCharacterSaveTransfersOffset_6552F8)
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

func TestDepartureRetiresOnlyTheDepartingPlayersMapTransfer(t *testing.T) {
	s := NewServer(nil, nil, strman.New())
	t.Cleanup(s.Server.Close)
	previousServer := noxServer
	noxServer = s
	t.Cleanup(func() { noxServer = previousServer })

	transferMask := memmap.PtrUint32(0x5D4594, legacy.PendingCharacterSaveTransfersOffset_6552F8)
	questSaveMask := memmap.PtrUint32(0x5D4594, legacy.QuestDisconnectAfterSaveOffset_7504E0)
	previousTransfers, previousQuestSaves := *transferMask, *questSaveMask
	t.Cleanup(func() {
		*transferMask, *questSaveMask = previousTransfers, previousQuestSaves
	})

	mapPath := filepath.Join(t.TempDir(), "arena.map")
	if err := os.WriteFile(mapPath, []byte("archive payload"), 0o600); err != nil {
		t.Fatal(err)
	}
	s.CurrentMapFilename_409B30 = func() string { return filepath.Base(mapPath) }
	s.MapSend.SetMapFile(mapPath)
	const departing, staying = 3, 4
	s.MapSend.StartSendShared(departing)
	s.MapSend.StartSendShared(staying)
	if active := s.MapSend.Active(); active != 2 {
		t.Fatalf("before departure: %d active map transfers, want two", active)
	}

	s.preparePlayerDeparture_4DE530(departing, server.PlayerDisconnectNormal)
	s.preparePlayerDeparture_4DE530(departing, server.PlayerDisconnectNormal)
	if active := s.MapSend.Active(); active != 1 {
		t.Fatalf("after departure: %d active map transfers, want one", active)
	}
	// The server may accept the replacement before it next services map sends.
	s.MapSend.StartSendShared(departing)
	if active := s.MapSend.Active(); active != 2 {
		t.Fatalf("after reusing the player slot: %d active map transfers, want two", active)
	}
}
