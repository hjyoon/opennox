package legacy

import (
	"bytes"
	"encoding/binary"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// GAME.EXE dispatches spell, guide and ability notices at 00493F8C, 0049404D and 00494106.
func receiveQuestAwardNotice_493F8C(data []byte) {
	id := uint32(binary.LittleEndian.Uint16(data[3:5]))
	player := lookupPlayerByNetCode417040(id)
	if !Nox_client_isConnected() || player == nil {
		return
	}
	self := player == LocalClientPlayer_853BB0()
	value := int(data[2])
	var title *uint16
	var key string
	switch data[1] {
	case 30:
		title = spellTitleWide(value)
		key = "plyrspel.c:AwardSpell"
		if !self {
			key = "plyrspel.c:AwardSpellToOther"
		}
	case 31:
		title = fieldGuideNameWide(value)
		key = "PlyrGide.c:AwardGuide"
		if !self {
			key = "PlyrGide.c:AwardGuideToOther"
		}
	case 32:
		title = alloc.InternCString16(AbilityDisplayName_425260(value))
		key = "ComAblty.c:AwardAbility"
		if !self {
			key = "ComAblty.c:AwardAbilityToOther"
		}
	}
	format := clientDecodeLocalizedText_40F1D0(key)
	var text [256]uint16
	if self {
		formatWideStringArgs(text[:], format, title, nil)
	} else {
		formatWideStringArgs(text[:], format, &player.NameFinal[0], title)
	}
	printCenteredText445490(&text[0])
}

// GAME.EXE 004941C7 (PE32 file offset 0x941C7) handles the key notice.
func receiveQuestKeyNotice_4941C7(data []byte) {
	keyOffsets := [...]uintptr{160948, 160988, 161028, 161068, 161112}
	if int(data[51]) >= len(keyOffsets) {
		return
	}
	item := (*byte)(memmap.PtrOff(0x587000, keyOffsets[data[51]]))
	title := clientDecodeLocalizedText_40F1D0(alloc.GoString(item))
	key := data[2:51]
	if n := bytes.IndexByte(key, 0); n >= 0 {
		key = key[:n]
	}
	format := clientDecodeLocalizedText_40F1D0(string(key))
	var text [256]uint16
	formatWideStringArgs(text[:], format, title, nil)
	printCenteredText445490(&text[0])
}
