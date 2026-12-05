package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const equipmentDeathSource = `C:\NoxPost\src\Server\Object\die\Die.c`

func equipmentDeathPosition(item *server.Object) *types.Pointf {
	if item.InvHolder != nil {
		return &item.InvHolder.WorldPosition
	}
	return &item.WorldPosition
}

func equipmentDeathMessage(holder *server.Object, format, name *uint16) {
	if holder == nil || !holder.Class().Has(object.ClassPlayer) {
		return
	}
	update := holder.UpdateData
	var text [256]uint16
	formatWideStringArgs(text[:], format, name, nil)
	sendLineMessageNative(update, &text[0])
}

func armorDeathPlural(item *server.Object) bool {
	s := GetServer().S()
	lang := s.Strings().Lang()
	if lang != 0 && lang != 1 {
		return false
	}
	definition := s.Modif.ArmorDefinitionByType_413270(int(item.TypeInd))
	if definition == nil || definition.Description16() == nil {
		return false
	}
	text := definition.Description16()
	length := legacyWideStringLength(text)
	if length == 0 {
		return false
	}
	last := *(*uint16)(unsafe.Add(unsafe.Pointer(text), 2*(length-1)))
	return last == 'S' || last == 's'
}

func equipmentArmorDeath(item *server.Object) {
	plural := armorDeathPlural(item)
	holder, position := item.InvHolder, equipmentDeathPosition(item)
	material := object.Material(item.Material)
	key := "ArmorDieGeneric"
	// The original generic cue used the low 32 bits of the position pointer.
	cue := sound.ID(int32(uint32(uintptr(unsafe.Pointer(position)))))
	for _, choice := range [...]struct {
		material object.Material
		key      string
		cue      sound.ID
	}{
		{object.MaterialMetal, "ArmorDieMetal", 806},
		{object.MaterialWood, "ArmorDieWood", 812},
		{object.MaterialAnimalHide, "ArmorDieHide", 809},
		{object.MaterialCloth, "ArmorDieCloth", 815},
	} {
		if material.Has(choice.material) {
			key, cue = choice.key, choice.cue
			if plural {
				key += "Plural"
			}
			break
		}
	}
	format := loadLocalizedString(key, equipmentDeathSource)
	name := objectItemNameNative4E77E0(item)
	equipmentDeathMessage(holder, format, name)
	GetServer().S().Audio.EventPos(cue, *position, 0, 0)
	GetServer().DelayedDelete(item)
}

func equipmentWeaponDeath(item *server.Object) {
	holder, position := item.InvHolder, equipmentDeathPosition(item)
	material := object.Material(item.Material)
	key := "WeaponDieGeneric"
	var name *uint16
	var cue sound.ID
	switch {
	case material.Has(object.MaterialMetal):
		key, cue = "WeaponDieMetal", 818
		name = objectItemNameNative4E77E0(item)
	case material.Has(object.MaterialWood):
		key, cue = "WeaponDieWood", 819
		name = objectItemNameNative4E77E0(item)
	default:
		name = alloc.InternCString16(GetServer().S().Armor.ArmorDisplayName_415B60(item))
	}
	format := loadLocalizedString(key, equipmentDeathSource)
	equipmentDeathMessage(holder, format, name)
	if cue != 0 {
		GetServer().S().Audio.EventPos(cue, *position, 0, 0)
	}
	GetServer().DelayedDelete(item)
}
