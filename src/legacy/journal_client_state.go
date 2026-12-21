package legacy

import (
	"strings"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	journalContentHeightOffset_6D8524 = 1064848 // GAME.EXE 0x469D25 stores the content height.
)

const (
	clientJournalWidth         = 260
	clientJournalHeight        = 150
	clientJournalTextInset     = 10
	clientJournalTextWidth     = clientJournalWidth - 2*clientJournalTextInset
	journalStringSource_5A9C40 = `C:\NoxPost\src\client\Gui\GUIJourn.c`
)

func journalEntryKey_469BFC(entry *server.PlayerJournal) string {
	return "Journal:" + alloc.GoStringS(entry.MessageKeyBuf[:])
}

func journalLocalizedText_40F1D0(key string) string {
	text := GetServer().S().OriginalLocalizedText_40F1D0(key, journalStringSource_5A9C40)
	text, _, _ = strings.Cut(text, "\x00")
	return text
}

func journalEntryText_469C44(key string, kind uint16) string {
	var prefix string
	switch kind {
	case 2:
		prefix = journalLocalizedText_40F1D0("Journal:QuestLabel")
	case 4:
		prefix = journalLocalizedText_40F1D0("Journal:CompletedLabel")
	case 8:
		prefix = journalLocalizedText_40F1D0("Journal:HintLabel")
	}
	return prefix + " " + journalLocalizedText_40F1D0(key)
}

// RebuildClientJournalHeight_469BC0 measures the journal at its fixed text width.
func RebuildClientJournalHeight_469BC0() {
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return
	}
	render := GetClient().R2()
	fontHeight := int32(render.FontHeight(nil))
	height := -fontHeight
	for entry := player.Journal; entry != nil; entry = entry.Next {
		text := journalEntryText_469C44(journalEntryKey_469BFC(entry), entry.EntryType)
		height += fontHeight + int32(render.GetStringSizeWrapped(nil, text, clientJournalTextWidth).Y)
	}
	*memmap.PtrInt32(0x5D4594, journalContentHeightOffset_6D8524) = max(0, height)
}

// Deprecated: use RebuildClientJournalHeight_469BC0.
func Nox_xxx_cliBuildJournalString_469BC0() {
	RebuildClientJournalHeight_469BC0()
}

// RefreshLocalizedJournal updates the journal after a live language or font change.
func RefreshLocalizedJournal() {
	if LocalClientPlayer_853BB0() == nil {
		return
	}
	RebuildClientJournalHeight_469BC0()
	refreshInventoryJournalScroll()
}

func journalEntryAddLegacy427500(unit *server.Object, message string, entryType uint16) *server.PlayerJournal {
	entry := GetServer().S().JournalEntryAdd427500(unit, message, entryType)
	if entry != nil && unit.ControllingPlayer().PlayerInd == server.HostPlayerIndex {
		RebuildClientJournalHeight_469BC0()
	}
	return entry
}
