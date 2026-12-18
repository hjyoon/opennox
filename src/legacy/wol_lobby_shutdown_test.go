package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestFinishWOLLobbyShutdownKeepsOwnersUntilStateNine(t *testing.T) {
	games, channels := wolGameListHead(), wolChannelHead()
	motdBytes := memmap.PtrUint32(0x5D4594, MOTDByteCountsOffset_69E04C)
	oldGames, oldChannels, oldMOTD, oldMOTDBytes := *games, *channels, motdBuffer_69E048, *motdBytes
	oldInternet, oldState, oldNotice := InternetGameFlag_85B7B0(), WOLStateWord_655408(), legacyWords.wolLostConnectionNotice_69F0D4
	oldTail, oldCursor := legacyWords.wolGameListTail_656258, legacyWords.wolGameListCursor_65625C
	oldCount, oldPopulation, oldSelection := legacyWords.wolListedChannelCount_655948, legacyWords.wolListedChannelPopulation_65594C, legacyWords.wolSelectedChannelGroup_655950
	t.Cleanup(func() {
		*games, *channels, motdBuffer_69E048, *motdBytes = oldGames, oldChannels, oldMOTD, oldMOTDBytes
		legacyWords.wolLostConnectionNotice_69F0D4 = oldNotice
		legacyWords.wolGameListTail_656258, legacyWords.wolGameListCursor_65625C = oldTail, oldCursor
		legacyWords.wolListedChannelCount_655948, legacyWords.wolListedChannelPopulation_65594C, legacyWords.wolSelectedChannelGroup_655950 = oldCount, oldPopulation, oldSelection
		SetInternetGameFlag_85B7B0(oldInternet)
		SetWOLStateWord_655408(oldState)
	})
	game, _ := alloc.New(wolGameListNode{})
	entry, _ := alloc.New(wolChannelListEntry{})
	channel, freeChannel := alloc.New(wolChannelGroup{})
	defer freeChannel()
	defer alloc.TryFreePtr(unsafe.Pointer(game))
	defer alloc.TryFreePtr(unsafe.Pointer(entry))
	channel.FirstEntry, channel.EntryCount, channel.LastEntryAddressPE32 = entry, 1, 1
	*games, *channels = game, channel
	motd := alloc.CallocC(4, 1)
	motdBuffer_69E048, *motdBytes = motd, 4
	defer func() {
		if motdBuffer_69E048 == motd {
			alloc.FreeWithCRT(motd)
		}
	}()
	legacyWords.wolLostConnectionNotice_69F0D4 = 0

	SetInternetGameFlag_85B7B0(2)
	SetWOLStateWord_655408(8)
	if FinishWOLLobbyShutdown_44632D() || *games != game || channel.FirstEntry != entry || motdBuffer_69E048 != motd || WOLConnectionLostNotice_69F0D4() {
		t.Fatal("active lobby state must retain its owners")
	}
	SetInternetGameFlag_85B7B0(0)
	SetWOLStateWord_655408(9)
	if FinishWOLLobbyShutdown_44632D() || *games != game || channel.FirstEntry != entry || motdBuffer_69E048 != motd || WOLConnectionLostNotice_69F0D4() {
		t.Fatal("local session must retain the WOL owners")
	}
	SetInternetGameFlag_85B7B0(2)
	if !FinishWOLLobbyShutdown_44632D() || *games != nil || *channels != channel || channel.FirstEntry != nil ||
		channel.EntryCount != 0 || channel.LastEntryAddressPE32 != 0 || motdBuffer_69E048 != nil || *motdBytes != 0 || !WOLConnectionLostNotice_69F0D4() {
		t.Fatal("the native shutdown must release game records, channel entries and the MOTD")
	}
}
