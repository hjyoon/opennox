package legacy

import (
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	journalContentHeightOffset_6D8524 = 1064848 // GAME.EXE 0x469D25 stores the content height.
)

const (
	clientJournalWidth     = 260
	clientJournalHeight    = 150
	clientJournalTextInset = 10
	clientJournalTextWidth = clientJournalWidth - 2*clientJournalTextInset
)

func clientJournalText(sm *strman.StringManager, entry *server.PlayerJournal) string {
	const file = `C:\NoxPost\src\client\Gui\GUIJourn.c`
	var label strman.ID
	switch entry.EntryType {
	case 2:
		label = "Journal:QuestLabel"
	case 4:
		label = "Journal:CompletedLabel"
	case 8:
		label = "Journal:HintLabel"
	}
	var prefix string
	if label != "" {
		prefix = sm.GetStringInFile(label, file)
	}
	key := strman.ID("Journal:" + alloc.GoStringS(entry.MessageKeyBuf[:]))
	return prefix + " " + sm.GetStringInFile(key, file)
}

func Nox_xxx_cliBuildJournalString_469BC0() {
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return
	}
	render := GetClient().R2()
	strings := GetServer().S().Strings()
	fontHeight := render.FontHeight(nil)
	height := -fontHeight
	for entry := player.Journal; entry != nil; entry = entry.Next {
		text := clientJournalText(strings, entry)
		height += fontHeight + render.GetStringSizeWrapped(nil, text, clientJournalTextWidth).Y
	}
	*memmap.PtrUint32(0x5D4594, journalContentHeightOffset_6D8524) = uint32(max(0, height))
}

// RefreshLocalizedJournal updates the journal after a live language or font change.
func RefreshLocalizedJournal() {
	if LocalClientPlayer_853BB0() == nil {
		return
	}
	Nox_xxx_cliBuildJournalString_469BC0()
	refreshInventoryJournalScroll()
}

func journalEntryAddLegacy427500(unit *server.Object, message string, entryType uint16) *server.PlayerJournal {
	entry := GetServer().S().JournalEntryAdd427500(unit, message, entryType)
	if entry != nil && unit.ControllingPlayer().PlayerInd == server.HostPlayerIndex {
		Nox_xxx_cliBuildJournalString_469BC0()
	}
	return entry
}
