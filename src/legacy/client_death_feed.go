package legacy

import (
	"encoding/binary"
	"image"
	"slices"
	"strings"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	deathFeedCapacity  = 100
	deathFeedRowHeight = 36

	informDeathAttackerOffset   = 0x02 // GAME.EXE 00495279 reads the attacking player's code.
	informDeathAssistantOffset  = 0x04 // GAME.EXE 00495289.
	informDeathVictimOffset     = 0x06 // GAME.EXE 00495295.
	informDeathSourceOffset     = 0x08 // GAME.EXE 00495247 remaps projectile types in this word.
	informDeathSourceKindOffset = 0x0A // GAME.EXE 00495239 reads the source category.
	deathFeedWeaponSourceKind   = 1
	deathFeedDamageSourceKind   = 2 // GAME.EXE 004955EE dispatches by damage type for this category.
)

const (
	deathFeedRingOffset_6F9AA8            = 1201428 // GAME.EXE 00495281 stores the death message record.
	deathFeedFallbackIconOffset_6FA408    = 1203828 // GAME.EXE 0049597A stores the fallback icon.
	deathFeedArcherBoltTypeOffset_6FA418  = 1203844 // GAME.EXE 0049591A caches the bolt type.
	deathFeedArcherArrowTypeOffset_6FA41C = 1203848 // GAME.EXE 00495935 caches the arrow type.
	deathFeedBowTypeOffset_6FA420         = 1203852 // GAME.EXE 00495950 caches the bow type.
	deathFeedCrossbowTypeOffset_6FA424    = 1203856 // GAME.EXE 0049596B caches the crossbow type.
)

type deathFeedEntry struct {
	attacker, assistant, victim uint32 // PE32 offsets 0x00, 0x04 and 0x08. Player IDs stored at 00495281 through 00495299.
	sourceCode                  uint32 // PE32 +0x0C. Weapon type or damage type, selected by the source kind.
	sourceKind                  uint32 // PE32 +0x10. GAME.EXE 004955E4 reads this before choosing the icon.
	frame                       uint32 // PE32 +0x14.
}

var (
	deathFeedFallbackIcon noxrender.ImageHandle
	deathFeedNameEscapes  = strings.NewReplacer("%%", "%", "%!", "!")
)

// addDeathFeedMessage_495210 normalizes the packet's weapon type and records
// the death before printing it. GAME.EXE PE32 file offset 0x095210.
func addDeathFeedMessage_495210(packet []byte) int32 {
	writeIndex := worldWordStorage.deathFeedWriteIndex_6FA410
	nextIndex := (writeIndex + 1) % deathFeedCapacity
	if nextIndex == worldWordStorage.deathFeedOldestIndex_6FA414 {
		worldWordStorage.deathFeedOldestIndex_6FA414 = (worldWordStorage.deathFeedOldestIndex_6FA414 + 1) % deathFeedCapacity
	}
	readNetCode := binary.LittleEndian.Uint16
	sourceKind := packet[informDeathSourceKindOffset]
	sourceField := packet[informDeathSourceOffset:informDeathSourceKindOffset]
	if sourceKind == deathFeedWeaponSourceKind {
		switch uint32(binary.LittleEndian.Uint16(sourceField)) {
		case memmap.Uint32(0x5D4594, deathFeedArcherBoltTypeOffset_6FA418):
			binary.LittleEndian.PutUint16(sourceField, memmap.Uint16(0x5D4594, deathFeedCrossbowTypeOffset_6FA424))
		case memmap.Uint32(0x5D4594, deathFeedArcherArrowTypeOffset_6FA41C):
			binary.LittleEndian.PutUint16(sourceField, memmap.Uint16(0x5D4594, deathFeedBowTypeOffset_6FA420))
		}
	}
	ring := memmap.PtrT[[deathFeedCapacity]deathFeedEntry](0x5D4594, deathFeedRingOffset_6F9AA8)
	entry := &ring[writeIndex]
	*entry = deathFeedEntry{
		attacker:   uint32(readNetCode(packet[informDeathAttackerOffset:])),
		assistant:  uint32(readNetCode(packet[informDeathAssistantOffset:])),
		victim:     uint32(readNetCode(packet[informDeathVictimOffset:])),
		sourceCode: uint32(binary.LittleEndian.Uint16(sourceField)),
		sourceKind: uint32(sourceKind),
		frame:      gameFrame(),
	}
	worldWordStorage.deathFeedWriteIndex_6FA410 = nextIndex
	consolePacketPrefix := [4]uint16{0, uint16(entry.attacker), uint16(entry.assistant), uint16(entry.victim)}
	return printDeathFeedMessage_4952E0(&consolePacketPrefix)
}

func drawDeathFeed() int32 {
	legacyWords.deathFeedDrawnRows_6FA40C = 0
	GetClient().R2().Data().SetAlphaEnabled(false)
	GetClient().R2().Data().SetColorMultiplication_4345F0(0)
	GetClient().R2().Data().SetColorization_434600(0)
	ring := memmap.PtrT[[deathFeedCapacity]deathFeedEntry](0x5D4594, deathFeedRingOffset_6F9AA8)
	maxRow := clientDisplayStorageNative.height / 4 / deathFeedRowHeight
	oldest := worldWordStorage.deathFeedOldestIndex_6FA414
	for index := oldest; index != worldWordStorage.deathFeedWriteIndex_6FA410; index = (index + 1) % deathFeedCapacity {
		if int32(legacyWords.deathFeedDrawnRows_6FA40C) > maxRow {
			break
		}
		if gameFrame()-ring[oldest].frame > 90 {
			oldest = (oldest + 1) % deathFeedCapacity
			worldWordStorage.deathFeedOldestIndex_6FA414 = oldest
			continue
		}
		drawDeathFeedEntry_495500(&ring[index])
		oldest = worldWordStorage.deathFeedOldestIndex_6FA414
		legacyWords.deathFeedDrawnRows_6FA40C++
	}
	return int32(worldWordStorage.deathFeedWriteIndex_6FA410)
}

func DrawDeathFeed_495430() { drawDeathFeed() }

func drawDeathFeedEntry_495500(entry *deathFeedEntry) uintptr {
	r := GetClient().R2()
	face := r.GetFonts().FontByName("large")
	name := func(netCode uint32) (string, bool) {
		if netCode == 0 {
			return "", false
		}
		p := lookupPlayerByNetCode417040(netCode)
		if p == nil {
			return "", false
		}
		return p.Name(), true
	}
	attacker, hasAttacker := name(entry.attacker)
	attacker = deathFeedNameEscapes.Replace(attacker)
	assistant, hasAssistant := name(entry.assistant)
	if hasAttacker && hasAssistant {
		assistant = "+" + assistant
	} else {
		assistant = deathFeedNameEscapes.Replace(assistant)
	}
	victim, _ := name(entry.victim)
	victim = deathFeedNameEscapes.Replace(victim)

	icon := deathFeedSourceIcon_4955E4(entry)
	var iconOffset, iconSize image.Point
	if icon != nil {
		if offset, size, ok := icon.Meta(); ok {
			iconOffset, iconSize = offset, size
		}
	}
	width := r.GetStringSizeWrapped(face, attacker, 0).X
	width += r.GetStringSizeWrapped(face, assistant, 0).X
	victimSize := r.GetStringSizeWrapped(face, victim, 0)
	width += iconSize.X + victimSize.X
	left := (int(clientDisplayStorageNative.width) - width - 10) / 2
	top := int(legacyWords.deathFeedDrawnRows_6FA40C) * deathFeedRowHeight
	r.DrawRectFilledAlpha(left-5, top, width+20, deathFeedRowHeight)
	textY := top + (deathFeedRowHeight-victimSize.Y)/2
	drawName := func(code *uint32, text string, x int) int {
		if *code == 0 {
			return x
		}
		data := GetClient().R2().Data()
		data.SetTextColorPacked(memmap.Uint32(0x5D4594, defaultLightGrayColorOffset_84EA00))
		if *code == uint32(ClientPlayerNetCode()) {
			data.SetTextColorPacked(worldWordStorage.clientHighlightColor_853BAC)
		}
		return r.DrawString(face, text, image.Pt(x, textY))
	}
	left = drawName(&entry.attacker, attacker, left)
	left = drawName(&entry.assistant, assistant, left)
	left += 5
	if icon != nil {
		r.DrawImageAt(icon, image.Pt(left-iconOffset.X, top+(deathFeedRowHeight-iconSize.Y)/2-iconOffset.Y))
	}
	if entry.victim == 0 {
		return uintptr(unsafe.Pointer(entry))
	}
	return uintptr(int32(drawName(&entry.victim, victim, left+iconSize.X+5)))
}

func deathFeedSourceIcon_4955E4(entry *deathFeedEntry) *noxrender.Image {
	var icon noxrender.ImageHandle
	switch entry.sourceKind {
	case deathFeedWeaponSourceKind:
		thing := GetClient().Cli().Things.TypeByInd(int(entry.sourceCode))
		if thing != nil {
			if thing.ObjClass.HasAny(object.ClassWeapon | object.ClassWand) {
				def := GetServer().S().Modif.WeaponDefinitionByType_413250(int(int32(entry.sourceCode)))
				applyDrawableEquipmentMaterials(def, nil)
			}
			icon = noxrender.ImageHandle(alloc.PointerFromNativeWord(uintptr(thing.PrettyImage)))
		}
	case deathFeedDamageSourceKind:
		switch entry.sourceCode {
		case 1, 12:
			icon = noxrender.ImageHandle(Nox_xxx_spellIcon_424A90(5))
		case 2:
			icon = AbilityIcon_425310(1, 0)
		case 4:
			icon = noxrender.ImageHandle(Nox_xxx_spellIcon_424A90(130))
		case 5:
			icon = noxrender.ImageHandle(Nox_xxx_spellIcon_424A90(60))
		case 9, 17:
			icon = noxrender.ImageHandle(Nox_xxx_spellIcon_424A90(43))
		case 15:
			icon = noxrender.ImageHandle(Nox_xxx_spellIcon_424A90(56))
		case 16:
			icon = noxrender.ImageHandle(Nox_xxx_spellIcon_424A90(16))
		}
	}
	if icon == nil {
		icon = deathFeedFallbackIcon
	}
	return GetClient().R2().GetBag().AsImage(icon)
}

func initDeathFeed() int32 {
	worldWordStorage.deathFeedOldestIndex_6FA414 = 0
	worldWordStorage.deathFeedWriteIndex_6FA410 = 0
	types := [...]string{"ArcherBolt", "ArcherArrow", "Bow", "CrossBow"}
	for i, typeName := range types {
		id := memmap.PtrT[uint32](0x5D4594, deathFeedArcherBoltTypeOffset_6FA418+uintptr(i)*4)
		if *id == 0 {
			*id = uint32(GetClient().Cli().Things.IndByID(typeName))
		}
	}
	deathFeedFallbackIcon = noxrender.ImageHandle(Nox_xxx_spellIcon_424A90(15))
	legacyIcon := uint32(uintptr(unsafe.Pointer(deathFeedFallbackIcon)))
	*memmap.PtrT[uint32](0x5D4594, deathFeedFallbackIconOffset_6FA408) = legacyIcon
	return int32(legacyIcon)
}

func InitDeathFeed_4958F0() { initDeathFeed() }

func deathMessagePlayer(code uint16) *server.Player {
	if code == 0 {
		return nil
	}
	return lookupPlayerByNetCode417040(uint32(code))
}

// printDeathFeedMessage_4952E0 formats the names from the first four words of
// the death packet. GAME.EXE PE32 file offset 0x0952E0.
func printDeathFeedMessage_4952E0(packetPrefix *[4]uint16) int32 {
	const path = `C:\NoxPost\src\client\Network\deathmsg.c`
	const attackerKey = "die.c:LocalizeAttacker"
	var attacker [128]uint16
	if player := deathMessagePlayer(packetPrefix[informDeathAttackerOffset/2]); player != nil {
		format := loadLocalizedString(attackerKey, path)
		formatWideStringArgs(attacker[:], format, &player.NameFinal[0], nil)
		if player := deathMessagePlayer(packetPrefix[informDeathAssistantOffset/2]); player != nil {
			n := slices.Index(attacker[:], 0)
			formatWideStringArgs(attacker[n:], alloc.InternCString16(" + %s"), &player.NameFinal[0], nil)
		}
	} else {
		nasty := loadLocalizedString("die.c:AttackerNasty", path)
		format := loadLocalizedString(attackerKey, path)
		formatWideStringArgs(attacker[:], format, nasty, nil)
	}
	var victim [64]uint16
	if player := deathMessagePlayer(packetPrefix[informDeathVictimOffset/2]); player != nil {
		format := loadLocalizedString("die.c:LocalizeVictim", path)
		formatWideStringArgs(victim[:], format, &player.NameFinal[0], nil)
	}

	var message [512]uint16
	format := (*uint16)(memmap.PtrOff(0x587000, 161668))
	formatWideStringArgs(message[:], format, &victim[0], &attacker[0])
	GetConsole().Print(console.ColorWhite, alloc.GoString16S(message[:]))
	return 1
}
