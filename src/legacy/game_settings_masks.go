package legacy

import (
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

func gameSettingsWeaponMask4536B0(mask *server.WeaponAllowanceMask) int32 {
	*mask = server.WeaponAllowanceMaskFromWord(0xffffffff)
	world := GetServer().S()
	var result int32
	for i := range server.PlayerWeaponCnt {
		result = 0
		bit := uint32(1) << i
		if ind := world.Weapons.WeaponTypeIndexForEquipBit_415840(bit); ind != 0 {
			if world.Types.ByInd(ind).Allowed() {
				result = 1
			} else {
				result = int32(mask.SetAllowed(bit, false))
			}
		}
	}
	return result
}

func gameSettingsArmorMask453710() uint32 {
	world := GetServer().S()
	value := uint32(0xFFFFFFFF)
	for i := range server.PlayerArmorCnt {
		bit := uint32(1) << i
		if ind := world.Armor.ArmorTypeIndexForEquipBit_415CD0(bit); ind != 0 && !world.Types.ByInd(ind).Allowed() {
			value &^= bit
		}
	}
	return value
}

func gameSettingsSpellMask454040(mask *server.SpellAllowanceMask) {
	if mask == nil {
		return
	}
	for i := range mask.Words {
		mask.Words[i] = 0xFFFFFFFF
	}
	spells := &GetServer().S().Spells
	for id := spell.ID(1); id < server.SpellsMax; id++ {
		def := spells.DefByInd(id)
		if def.IsValid() && spells.Flags(id)&0x7000000 != 0 && !def.IsEnabled() {
			mask.SetAllowed(id, false)
		}
	}
}
