package legacy

import (
	"encoding/binary"
	"image"
	"slices"
	"strings"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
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
)

type deathFeedEntry struct {
	attacker, assistant, victim uint32
	weapon, kind, frame         uint32
}

var (
	deathFeedFallbackIcon noxrender.ImageHandle
	deathFeedNameEscapes  = strings.NewReplacer("%%", "%", "%!", "!")
)

func addDeathFeedMessage(packet []byte) int32 {
	index := worldWordStorage.death_message_word_1203836
	next := (index + 1) % deathFeedCapacity
	if next == worldWordStorage.death_message_word_1203840 {
		worldWordStorage.death_message_word_1203840 = (worldWordStorage.death_message_word_1203840 + 1) % deathFeedCapacity
	}
	read := binary.LittleEndian.Uint16
	if packet[10] == 1 {
		switch uint32(read(packet[8:10])) {
		case memmap.Uint32(0x5D4594, 1203844):
			binary.LittleEndian.PutUint16(packet[8:10], memmap.Uint16(0x5D4594, 1203856))
		case memmap.Uint32(0x5D4594, 1203848):
			binary.LittleEndian.PutUint16(packet[8:10], memmap.Uint16(0x5D4594, 1203852))
		}
	}
	ring := memmap.PtrT[[deathFeedCapacity]deathFeedEntry](0x5D4594, 1201428)
	ring[index] = deathFeedEntry{
		attacker:  uint32(read(packet[2:4])),
		assistant: uint32(read(packet[4:6])),
		victim:    uint32(read(packet[6:8])),
		weapon:    uint32(read(packet[8:10])),
		kind:      uint32(packet[10]),
		frame:     gameFrame(),
	}
	worldWordStorage.death_message_word_1203836 = next
	words := [4]uint16{0, uint16(ring[index].attacker), uint16(ring[index].assistant), uint16(ring[index].victim)}
	return printDeathFeedMessage(&words)
}

func drawDeathFeed() int32 {
	legacyWords.dword_5d4594_1203832 = 0
	GetClient().R2().Data().SetAlphaEnabled(false)
	GetClient().R2().Data().SetColorMultiplication_4345F0(0)
	GetClient().R2().Data().SetColorization_434600(0)
	ring := memmap.PtrT[[deathFeedCapacity]deathFeedEntry](0x5D4594, 1201428)
	maxRow := legacyUint32(clientDisplayStorageNative.height / 4 / deathFeedRowHeight)
	oldest := worldWordStorage.death_message_word_1203840
	for index := oldest; index != worldWordStorage.death_message_word_1203836; index = (index + 1) % deathFeedCapacity {
		if legacyWords.dword_5d4594_1203832 > maxRow {
			break
		}
		if gameFrame()-ring[oldest].frame > 90 {
			oldest = (oldest + 1) % deathFeedCapacity
			worldWordStorage.death_message_word_1203840 = oldest
			continue
		}
		drawDeathFeedEntry(&ring[index])
		oldest = worldWordStorage.death_message_word_1203840
		legacyWords.dword_5d4594_1203832++
	}
	return int32(worldWordStorage.death_message_word_1203836)
}

func Sub_495430() { drawDeathFeed() }

func drawDeathFeedEntry(entry *deathFeedEntry) uintptr {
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

	icon := deathFeedIcon(entry)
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
	top := int(legacyWords.dword_5d4594_1203832) * deathFeedRowHeight
	r.DrawRectFilledAlpha(left-5, top, width+20, deathFeedRowHeight)
	textY := top + (deathFeedRowHeight-victimSize.Y)/2
	drawName := func(code *uint32, text string, x int) int {
		if *code == 0 {
			return x
		}
		GetClient().R2().Data().SetTextColor(noxcolor.RGBA5551(memmap.Int32(0x5D4594, 2597996)))
		if *code == uint32(ClientPlayerNetCode()) {
			GetClient().R2().Data().SetTextColor(noxcolor.RGBA5551(int32(worldWordStorage.local_player_color)))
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

func deathFeedIcon(entry *deathFeedEntry) *noxrender.Image {
	var icon noxrender.ImageHandle
	switch entry.kind {
	case 1:
		thing := GetClient().Cli().Things.TypeByInd(int(entry.weapon))
		if thing != nil {
			if thing.ObjClass.HasAny(object.ClassWeapon | object.ClassWand) {
				def := GetServer().S().Modif.WeaponDefinitionByType_413250(int(int32(entry.weapon)))
				applyDrawableEquipmentMaterials(def, nil)
			}
			icon = noxrender.ImageHandle(alloc.PointerFromNativeWord(uintptr(thing.PrettyImage)))
		}
	case 2:
		switch entry.weapon {
		case 1, 12:
			icon = noxrender.ImageHandle(Nox_xxx_spellIcon_424A90(5))
		case 2:
			icon = Nox_xxx_spellGetAbilityIcon_425310(1, 0)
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
	worldWordStorage.death_message_word_1203840 = 0
	worldWordStorage.death_message_word_1203836 = 0
	types := [...]string{"ArcherBolt", "ArcherArrow", "Bow", "CrossBow"}
	for i, typeName := range types {
		id := memmap.PtrT[uint32](0x5D4594, 1203844+uintptr(i)*4)
		if *id == 0 {
			*id = uint32(GetClient().Cli().Things.IndByID(typeName))
		}
	}
	deathFeedFallbackIcon = noxrender.ImageHandle(Nox_xxx_spellIcon_424A90(15))
	legacyIcon := uint32(uintptr(unsafe.Pointer(deathFeedFallbackIcon)))
	*memmap.PtrT[uint32](0x5D4594, 1203828) = legacyIcon
	return int32(legacyIcon)
}

func Sub_4958F0() { initDeathFeed() }

func deathMessagePlayer(code uint16) *server.Player {
	if code == 0 {
		return nil
	}
	return lookupPlayerByNetCode417040(uint32(code))
}

func printDeathFeedMessage(words *[4]uint16) int32 {
	const path = `C:\NoxPost\src\client\Network\deathmsg.c`
	const attackerKey = "die.c:LocalizeAttacker"
	var attacker [128]uint16
	if player := deathMessagePlayer(words[1]); player != nil {
		format := loadLocalizedString(attackerKey, path)
		formatWideStringArgs(attacker[:], format, &player.NameFinal[0], nil)
		if player := deathMessagePlayer(words[2]); player != nil {
			n := slices.Index(attacker[:], 0)
			formatWideStringArgs(attacker[n:], alloc.InternCString16(" + %s"), &player.NameFinal[0], nil)
		}
	} else {
		nasty := loadLocalizedString("die.c:AttackerNasty", path)
		format := loadLocalizedString(attackerKey, path)
		formatWideStringArgs(attacker[:], format, nasty, nil)
	}
	var victim [64]uint16
	if player := deathMessagePlayer(words[3]); player != nil {
		format := loadLocalizedString("die.c:LocalizeVictim", path)
		formatWideStringArgs(victim[:], format, &player.NameFinal[0], nil)
	}

	var message [512]uint16
	format := (*uint16)(memmap.PtrOff(0x587000, 161668))
	formatWideStringArgs(message[:], format, &victim[0], &attacker[0])
	GetConsole().Print(console.ColorWhite, alloc.GoString16S(message[:]))
	return 1
}
