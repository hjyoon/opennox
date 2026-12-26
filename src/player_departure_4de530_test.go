package opennox

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestPreparePlayerDepartureRecordsWestwoodStats(t *testing.T) {
	s := NewServer(nil, nil, strman.New())
	t.Cleanup(s.Server.Close)
	oldServer := noxServer
	noxServer = s
	oldFlags := noxflags.GetGame()
	oldMode, oldInternet := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	t.Cleanup(func() {
		noxServer = oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
	})

	const recordCount, recordSize, reasonOffset = 8, 32, 21
	records := memmap.PtrT[[recordCount][recordSize]byte](0x5D4594, 0x666DD0-0x5D4594)
	oldRecords := *records
	transferMask := memmap.PtrUint32(0x5D4594, legacy.PendingCharacterSaveTransfersOffset_6552F8)
	questSaveMask := memmap.PtrUint32(0x5D4594, legacy.QuestDisconnectAfterSaveOffset_7504E0)
	importantMask := legacy.ImportantRecipientMaskPtr_85B404()
	oldTransfers, oldQuestSaves, oldImportant := *transferMask, *questSaveMask, *importantMask
	t.Cleanup(func() {
		*records = oldRecords
		*transferMask, *questSaveMask, *importantMask = oldTransfers, oldQuestSaves, oldImportant
	})

	for _, mode := range []int{0, 1, 2} {
		legacy.SetConnectionMode_43AF50(mode)
		for _, flags := range []noxflags.GameFlag{
			0, noxflags.GameModeChat, noxflags.GameModeQuest,
			noxflags.GameOnline | noxflags.GameModeArena,
			noxflags.GameOnline | noxflags.GameModeChat,
			noxflags.GameOnline | noxflags.GameModeQuest,
		} {
			noxflags.ResetGame()
			noxflags.SetGame(flags)
			for _, index := range []int32{-1, 0, 7} {
				for _, reason := range []int8{server.PlayerDisconnectNormal, server.PlayerDisconnectTimedOut, server.PlayerDisconnectKicked} {
					t.Run(fmt.Sprintf("mode-%d/flags-%x/index-%d/reason-%d", mode, uint32(flags), index, reason), func(t *testing.T) {
						const playerIndex = 3
						player := s.Players.ResetInd(playerIndex)
						player.StatsRecordIndex = index
						for i := range records {
							for j := range records[i] {
								records[i][j] = byte(i*recordSize + j)
							}
						}
						want := *records
						if mode == 1 && flags&noxflags.GameOnline != 0 &&
							flags&(noxflags.GameModeChat|noxflags.GameModeQuest) == 0 && index >= 0 {
							want[index][reasonOffset] = byte(reason)
						}
						s.preparePlayerDeparture_4DE530(playerIndex, reason)
						for i := range want {
							if records[i] != want[i] {
								t.Errorf("stats record %d = %x, want %x", i, records[i], want[i])
							}
						}
					})
				}
			}
		}
	}
}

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

func TestPreparePlayerDepartureKeepsPendingSavesWithTheActiveApp(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousServer := noxServer
	previousMode, previousInternet := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	t.Cleanup(func() {
		noxServer = previousServer
		legacy.SetConnectionMode_43AF50(int(previousMode))
		legacy.SetInternetGameFlag_85B7B0(previousInternet)
	})
	legacy.SetConnectionMode_43AF50(2)
	active := NewServer(nil, nil, strman.New())
	other := NewServer(nil, nil, strman.New())
	t.Cleanup(active.Server.Close)
	t.Cleanup(other.Server.Close)
	t.Cleanup(other.ownedImportantPackets.ReleaseOwned)
	noxServer = active

	transfer := memmap.PtrUint32(0x5D4594, legacy.PendingCharacterSaveTransfersOffset_6552F8)
	quest := memmap.PtrUint32(0x5D4594, legacy.QuestDisconnectAfterSaveOffset_7504E0)
	oldTransfer, oldQuest := *transfer, *quest
	t.Cleanup(func() { *transfer, *quest = oldTransfer, oldQuest })

	const departing = 7
	const transferOther = 0xa0000000
	const questOther = 0x00200000
	*transfer, *quest = transferOther|1<<departing, questOther|1<<departing
	other.preparePlayerDeparture_4DE530(departing, server.PlayerDisconnectNormal)
	if *transfer != transferOther|1<<departing || *quest != questOther|1<<departing {
		t.Errorf("another match changed pending saves to %#x/%#x", *transfer, *quest)
	}
	active.preparePlayerDeparture_4DE530(departing, server.PlayerDisconnectNormal)
	if *transfer != transferOther || *quest != questOther {
		t.Errorf("active departure saved flags %#x/%#x, want %#x/%#x", *transfer, *quest, transferOther, questOther)
	}
}

func TestPreparePlayerDepartureKeepsWestwoodStatsWithTheActiveApp(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	oldServer := noxServer
	oldMode, oldInternet := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	t.Cleanup(func() {
		noxServer = oldServer
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
	})
	legacy.SetConnectionMode_43AF50(1)
	legacy.SetInternetGameFlag_85B7B0(0)
	active := NewServer(nil, nil, strman.New())
	other := NewServer(nil, nil, strman.New())
	t.Cleanup(active.Server.Close)
	t.Cleanup(other.Server.Close)
	t.Cleanup(other.ownedImportantPackets.ReleaseOwned)
	noxServer = active
	active.GameFlags.Flags_5D53A4 = noxflags.GameOnline | noxflags.GameModeArena
	other.GameFlags.Flags_5D53A4 = noxflags.GameModeArena
	other.ConnectionMode_59C56C = 2
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()

	const slot, reasonOffset = 3, 21
	active.Players.ResetInd(slot).StatsRecordIndex = 0
	other.Players.ResetInd(slot).StatsRecordIndex = 0
	record := memmap.PtrT[[32]byte](0x5D4594, 0x666DD0-0x5D4594)
	before := *record
	transferMask := memmap.PtrUint32(0x5D4594, legacy.PendingCharacterSaveTransfersOffset_6552F8)
	questSaveMask := memmap.PtrUint32(0x5D4594, legacy.QuestDisconnectAfterSaveOffset_7504E0)
	importantMask := legacy.ImportantRecipientMaskPtr_85B404()
	oldTransfers, oldQuestSaves, oldRecipients := *transferMask, *questSaveMask, *importantMask
	t.Cleanup(func() {
		*record = before
		*transferMask, *questSaveMask, *importantMask = oldTransfers, oldQuestSaves, oldRecipients
	})
	record[reasonOffset] = 0x79
	other.preparePlayerDeparture_4DE530(slot, server.PlayerDisconnectTimedOut)
	if got := record[reasonOffset]; got != 0x79 {
		t.Errorf("LAN departure changed the app's Westwood reason to %#x", got)
	}
	active.preparePlayerDeparture_4DE530(slot, server.PlayerDisconnectNormal)
	if got := record[reasonOffset]; got != byte(server.PlayerDisconnectNormal) {
		t.Errorf("active Westwood reason %#x, want %#x", got, server.PlayerDisconnectNormal)
	}
}
