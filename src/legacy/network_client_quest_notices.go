package legacy

import (
	"bytes"
	"encoding/binary"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func clientQuestAwardNotice(data []byte) {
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
		title = alloc.InternCString16(Nox_xxx_abilityGetName_0_425260(value))
		key = "ComAblty.c:AwardAbility"
		if !self {
			key = "ComAblty.c:AwardAbilityToOther"
		}
	}
	format := loadLocalizedString(key, clientDecodeStringsFile)
	var text [256]uint16
	if self {
		formatWideStringArgs(text[:], format, title, nil)
	} else {
		formatWideStringArgs(text[:], format, &player.NameFinal[0], title)
	}
	printCenteredText445490(&text[0])
}

func clientQuestKeyNotice(data []byte) {
	keyOffsets := [...]uintptr{160948, 160988, 161028, 161068, 161112}
	if int(data[51]) >= len(keyOffsets) {
		return
	}
	item := (*byte)(memmap.PtrOff(0x587000, keyOffsets[data[51]]))
	title := loadLocalizedString(alloc.GoString(item), clientDecodeStringsFile)
	key := data[2:51]
	if n := bytes.IndexByte(key, 0); n >= 0 {
		key = key[:n]
	}
	format := loadLocalizedString(string(key), clientDecodeStringsFile)
	var text [256]uint16
	formatWideStringArgs(text[:], format, title, nil)
	printCenteredText445490(&text[0])
}
