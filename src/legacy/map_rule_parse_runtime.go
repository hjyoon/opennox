package legacy

import (
	"bytes"
	"math/bits"
	"os"
	"unsafe"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const mapRuleLineWidth = 256

type mapRuleNote struct {
	link          intrusiveListNode425760  // PE32 +0x00.
	preservedLine [mapRuleLineWidth]uint16 // PE32 +0x0C. 0057A5F7 copies the original line here.
}

func loadMapRuleFile_57A3F0(path string, settings *server.Settings2, notes *intrusiveListNode425760, mode noxflags.GameFlag) bool {
	return loadMapRuleFileWith(ifs.Open, path, settings, notes, mode)
}

func loadMapRuleFileWith(open func(string) (*os.File, error), path string, settings *server.Settings2, notes *intrusiveListNode425760, mode noxflags.GameFlag) bool {
	legacyWords.mapRuleSectionMode_83C808 = legacyUint32(noxflags.GameModeMask)
	r, err := open(path)
	if err != nil {
		return false
	}
	file := binfile.NewTextFile(r)
	defer file.Close()

	var wide [mapRuleLineWidth - 1]uint16
	for {
		data, err := file.ReadStringLimit(mapRuleLineWidth - 1)
		data, _, _ = bytes.Cut(data, []byte{0})
		data = bytes.TrimSuffix(data, []byte{'\n'})
		for i, b := range data {
			wide[i] = uint16(b)
		}
		if len(data) != 0 {
			parseMapRuleLine_57A4D0(wide[:len(data)], settings, notes, mode)
		}
		if err != nil {
			return true
		}
	}
}

func parseMapRuleLine_57A4D0(line []uint16, settings *server.Settings2, notes *intrusiveListNode425760, mode noxflags.GameFlag) {
	activeGameSettingsIndex_416580()
	tokens := splitMapRuleLine(line)
	if len(tokens) == 0 || applyMapRuleTokens_57A620(tokens, settings, mode) || notes == nil {
		return
	}
	note, _ := alloc.New(mapRuleNote{})
	if note == nil {
		return
	}
	copy(note.preservedLine[:mapRuleLineWidth-1], line)
	intrusiveListBefore4258E0(notes, &note.link)
}

func mapRuleWide(ptr unsafe.Pointer) []uint16 {
	n := alloc.StrLenN((*uint16)(ptr), mapRuleLineWidth-1)
	return unsafe.Slice((*uint16)(ptr), n)
}

func splitMapRuleLine(line []uint16) [][]uint16 {
	var tokens [][]uint16
	pos := 0
	quoted := len(line) > 0 && line[0] == '"'
	if quoted {
		pos++
	}
	for pos < len(line) {
		for pos < len(line) && mapRuleSeparator(line[pos], quoted) {
			pos++
		}
		start := pos
		for pos < len(line) && !mapRuleSeparator(line[pos], quoted) {
			pos++
		}
		if start == pos {
			break
		}
		tokens = append(tokens, line[start:pos])
		if pos == len(line) {
			break
		}
		pos++

		// Stock checks for a quote before skipping separators. A quoted token
		// advances the quote check by one extra code unit.
		look := pos
		if quoted {
			look++
		}
		quoted = look < len(line) && line[look] == '"'
		if quoted {
			pos = look + 1
		}
	}
	return tokens
}

func mapRuleSeparator(ch uint16, quoted bool) bool {
	if quoted {
		return ch == '"' || ch == '\n' || ch == '\r'
	}
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'
}

func mapRuleKeyword(token []uint16, keyword string) bool {
	if len(token) != len(keyword) {
		return false
	}
	for i, ch := range token {
		if ch >= 'A' && ch <= 'Z' {
			ch += 'a' - 'A'
		}
		if ch != uint16(keyword[i]) {
			return false
		}
	}
	return true
}

func mapRuleNarrow(token []uint16) string {
	// nox_sprintf("%S") stores the low byte of each UTF-16 code unit.
	narrow := make([]byte, 0, len(token))
	for _, ch := range token {
		if byte(ch) == 0 {
			break
		}
		narrow = append(narrow, byte(ch))
	}
	return string(narrow)
}

func applyMapRuleTokens_57A620(tokens [][]uint16, settings *server.Settings2, mode noxflags.GameFlag) bool {
	if len(tokens) == 0 {
		return false
	}
	if section := mapRuleModeFromHeader_57AE30(mapRuleNarrow(tokens[0])); section != 0 {
		legacyWords.mapRuleSectionMode_83C808 = legacyUint32(section)
		return mode == section
	}
	active := noxflags.GameFlag(legacyWords.mapRuleSectionMode_83C808)
	if active&mode == 0 || len(tokens) != 4 || !mapRuleKeyword(tokens[0], "set") {
		return false
	}
	off := mapRuleKeyword(tokens[3], "off")
	switch {
	case mapRuleKeyword(tokens[1], "spell"):
		if !applyMapRuleSpell(settings, tokens[2], off) {
			return false
		}
	case mapRuleKeyword(tokens[1], "weapon"):
		if !noxflags.HasGame(noxflags.GameHost) || !applyMapRuleWeapon(settings, tokens[2], off) {
			return false
		}
	case mapRuleKeyword(tokens[1], "armor"):
		if !noxflags.HasGame(noxflags.GameHost) || !applyMapRuleArmor(settings, tokens[2], off) {
			return false
		}
	default:
		return false
	}
	return mode == noxflags.GameFlag(legacyWords.mapRuleSectionMode_83C808)
}

func applyMapRuleSpell(settings *server.Settings2, token []uint16, off bool) bool {
	spellID := spell.ParseID(mapRuleNarrow(token))
	if spellID <= 0 {
		spellID = GetServer().S().Spells.ByTitle(alloc.GoString16S(token))
	}
	if spellID == 0 || !GetServer().S().Spells.DefByInd(spellID).IsValid() {
		return false
	}
	if GetServer().S().Spells.Flags(spellID)&0x7000000 != 0 && off {
		setMapRuleSpellAllowed_453FA0(unsafe.Pointer(&settings.AllowedSpellMask), int32(spellID), false)
	}
	return true
}

func applyMapRuleWeapon(settings *server.Settings2, token []uint16, off bool) bool {
	thing := GetServer().S().WeaponTypeByThingID_415A30(mapRuleNarrow(token))
	if thing == nil {
		return false
	}
	mask := int32(GetServer().S().Weapons.WeaponEquipBitForTypeIndex_415880(int(int32(thing.Ind()))))
	if mask == 0 {
		return false
	}

	// The original signed shift loop starts one byte before the weapon bits.
	// Positive masks advance it to the byte containing the highest set bit.
	offset := -1
	if mask > 0 {
		offset = (bits.Len32(uint32(mask)) - 1) / 8
		mask >>= 8 * offset
	}
	slot := (*byte)(unsafe.Add(unsafe.Pointer(&settings.AllowedWeaponMask[0]), offset))
	if off {
		*slot &^= byte(mask)
	} else {
		*slot |= byte(mask)
	}
	return true
}

func applyMapRuleArmor(settings *server.Settings2, token []uint16, off bool) bool {
	thing := GetServer().S().ArmorTypeByThingID_415EC0(mapRuleNarrow(token))
	if thing == nil {
		return false
	}
	mask := uint32(GetServer().S().Armor.ArmorEquipBitForTypeIndex_415D10(int(int32(thing.Ind()))))
	if mask == 0 {
		return false
	}
	if off {
		settings.AllowedArmorMask &^= mask
	} else {
		settings.AllowedArmorMask |= mask
	}
	return true
}

func setMapRuleSpellAllowed_453FA0(allowedSpellMask unsafe.Pointer, spellIndex int32, allowed bool) int32 {
	wordIndex := uint8(spellIndex / 32)
	spellBit := uint32(1) << (uint32(spellIndex) & 31)
	maskWord := (*uint32)(unsafe.Add(allowedSpellMask, uintptr(wordIndex)*4))
	if allowed {
		*maskWord |= spellBit
		return int32(spellBit)
	}
	*maskWord &^= spellBit
	return int32(^spellBit)
}
