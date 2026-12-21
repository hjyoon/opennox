package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
)

const (
	tooltipWeaponDefinitionClasses_4BF091 = object.ClassFlag | object.ClassWeapon | object.ClassWand
	tooltipEquipmentClasses_4BF080        = tooltipWeaponDefinitionClasses_4BF091 | object.ClassArmor
	tooltipOblivionWeapons_4BF10A         = object.WeaponStaffOblivionHalberd | object.WeaponStaffOblivionHeart |
		object.WeaponStaffOblivionWierdling | object.WeaponStaffOblivionOrb
)

type clientItemTooltipDeps_4BF050 struct {
	scratch, initial, space, prefixFormat *uint16
	copyText, appendText                  func(*uint16, *uint16)
	formatText                            func(*uint16, *uint16, unsafe.Pointer)
	prettyName                            func(uint32) *uint16
	typeName                              func(uint32) *byte
	weaponDef, armorDef                   func(uint32) *server.Modifier
	language                              func() int
	loadString                            func(string, int) *uint16
	spellTitle, creatureName, abilityName func(uint32) *uint16
	unitCode                              func(*client.Drawable) uint16
	send                                  func(int, []byte, *server.Object, int) int
}

// clientItemTooltipWide_4BF050 restores the complete GAME.EXE tooltip contract.
// Drawable identity and modifier/string pointers are native-width; only the
// four-byte book information request is serialized as fixed-width wire data.
func clientItemTooltipWide_4BF050(drawable *client.Drawable, deps clientItemTooltipDeps_4BF050) *uint16 {
	*deps.scratch = 0
	deps.copyText(deps.scratch, deps.initial)
	if drawable == nil {
		return deps.scratch
	}
	class := drawable.Class()
	switch {
	case class.HasAny(tooltipEquipmentClasses_4BF080):
		return equipmentTooltip_4BF08B(drawable, class, deps)
	case class.Has(object.ClassInfoBook):
		return informationBookTooltip_4BF4E8(drawable, deps)
	default:
		return prettyNameTooltip_4BF76F(drawable, deps)
	}
}

func prettyNameTooltip_4BF76F(drawable *client.Drawable, deps clientItemTooltipDeps_4BF050) *uint16 {
	if name := deps.prettyName(drawable.TypeIDVal); name != nil {
		return name
	}
	return deps.scratch
}

func informationBookTooltip_4BF4E8(drawable *client.Drawable, deps clientItemTooltipDeps_4BF050) *uint16 {
	bookClass := drawable.SubClass().AsBook()
	var kind object.BookClass
	var pendingID uint32
	var title func(uint32) *uint16
	switch {
	case bookClass.Has(object.BookSpell):
		kind, pendingID, title = object.BookSpell, 137, deps.spellTitle
	case bookClass.Has(object.BookFieldGuide):
		kind, pendingID, title = object.BookFieldGuide, 41, deps.creatureName
	case bookClass.Has(object.BookAbility):
		kind, pendingID, title = object.BookAbility, 6, deps.abilityName
	default:
		return prettyNameTooltip_4BF76F(drawable, deps)
	}
	entry := drawable.BookEntryIDWord()
	entryID := *entry
	if entryID == 0 {
		packet := [4]byte{0xE2, 0, 0, byte(kind)}
		binary.LittleEndian.PutUint16(packet[1:3], deps.unitCode(drawable))
		// The network callback can synchronously replace the pending ID.
		*entry = pendingID
		deps.send(31, packet[:], nil, 1)
		return deps.scratch
	}
	if entryID == pendingID {
		return deps.scratch
	}
	appendText := func(p *uint16) { deps.appendText(deps.scratch, p) }
	language := deps.language()
	// Prefix-first branches reload the entry ID after the string lookup.
	if kind == object.BookFieldGuide {
		if language == 3 || language == 5 {
			appendText(deps.loadString("LoreScroll", 313))
			appendText(deps.space)
			appendText(title(*entry))
		} else {
			deps.formatText(deps.scratch, deps.prefixFormat, unsafe.Pointer(title(entryID)))
			appendText(deps.loadString("LoreScroll", 320))
		}
	} else if language == 6 {
		appendText(title(entryID))
		appendText(deps.space)
		line := 288
		if kind == object.BookAbility {
			line = 342
		}
		appendText(deps.loadString("BookOf", line))
	} else {
		line := 292
		if kind == object.BookAbility {
			line = 346
		}
		deps.formatText(deps.scratch, deps.prefixFormat, unsafe.Pointer(deps.loadString("BookOf", line)))
		appendText(title(*entry))
	}
	return deps.scratch
}

func equipmentTooltip_4BF08B(drawable *client.Drawable, class object.Class, deps clientItemTooltipDeps_4BF050) *uint16 {
	var def *server.Modifier
	if class.HasAny(tooltipWeaponDefinitionClasses_4BF091) {
		def = deps.weaponDef(drawable.TypeIDVal)
	} else {
		def = deps.armorDef(drawable.TypeIDVal)
	}
	if def == nil {
		name := deps.typeName(drawable.TypeIDVal)
		format := deps.loadString("NoArmsInfo", 53)
		deps.formatText(deps.scratch, format, unsafe.Pointer(name))
		return deps.scratch
	}
	var effectiveness, material, firstEnchantment, secondEnchantment *uint16
	weapon := drawable.Class().Has(object.ClassWeapon)
	// The entry class was already selected above. The definition callback may
	// change the live class; GAME.EXE does not add another class-validity guard.
	item := (*client.DrawableUnionItem)(unsafe.Pointer(&drawable.Union))
	if !weapon || !drawable.SubClass().AsWeapon().HasAny(tooltipOblivionWeapons_4BF10A) {
		if m := (*server.ModifierEff)(item.EffectivenessModifier); m != nil {
			effectiveness = m.Description16()
		}
		if m := (*server.ModifierEff)(item.MaterialModifier); m != nil {
			material = m.Description16()
		}
	}
	base := def.Description16()
	if !weapon || !drawable.SubClass().AsWeapon().HasAny(tooltipOblivionWeapons_4BF10A) {
		if m := (*server.ModifierEff)(item.FirstEnchantment); m != nil {
			firstEnchantment = m.Description16()
		}
		if m := (*server.ModifierEff)(item.SecondEnchantment); m != nil {
			secondEnchantment = m.SecondaryDescription16()
		}
	}
	// Presence means a non-null UTF-16 pointer, not a nonempty decoded Go
	// string. Empty descriptions still contribute GAME.EXE's exact spaces.
	appendText := func(p *uint16) { deps.appendText(deps.scratch, p) }
	prefix := func(p *uint16) {
		if p != nil {
			appendText(p)
			appendText(deps.space)
		}
	}
	suffix := func(p *uint16) {
		if p != nil {
			appendText(deps.space)
			appendText(p)
		}
	}
	switch deps.language() {
	case 2:
		appendText(base)
		suffix(firstEnchantment)
		suffix(secondEnchantment)
		prefix(material)
		suffix(effectiveness)
	case 3:
		prefix(effectiveness)
		appendText(base)
		suffix(material)
		suffix(firstEnchantment)
		suffix(secondEnchantment)
	case 5:
		appendText(base)
		suffix(material)
		suffix(effectiveness)
		suffix(firstEnchantment)
		suffix(secondEnchantment)
	case 6:
		prefix(effectiveness)
		prefix(firstEnchantment)
		prefix(secondEnchantment)
		suffix(material)
		appendText(base)
	default:
		prefix(effectiveness)
		prefix(material)
		appendText(base)
		suffix(firstEnchantment)
		suffix(secondEnchantment)
	}
	return deps.scratch
}
