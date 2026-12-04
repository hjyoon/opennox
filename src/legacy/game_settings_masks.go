package legacy

import (
	"unsafe"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

func gameSettingsWeaponMask4536B0(p *uint32) int32 {
	*p = 0xFFFFFFFF
	flag := uint32(1)
	bit := byte(1)
	off := uintptr(0)
	var result int32
	for i := 0; i < 27; i++ {
		result = int32(GetServer().S().Weapons.WeaponTypeIndexForEquipBit_415840(flag))
		if result != 0 {
			result = int32(bool2int(GetServer().S().Types.ByInd(int(result)).Allowed()))
			if result == 0 {
				result = int32(^bit)
				*(*byte)(unsafe.Add(unsafe.Pointer(p), off)) &^= bit
			}
		}
		if bit == 128 {
			bit = 1
			off++
		} else {
			bit *= 2
		}
		flag *= 2
	}
	return result
}

func gameSettingsEquipmentAllowed453710() uint32 {
	value := uint32(0xFFFFFFFF)
	flag := uint32(1)
	for i := 0; i < 26; i++ {
		v := GetServer().S().Armor.ArmorTypeIndexForEquipBit_415CD0(flag)
		if v != 0 && !GetServer().S().Types.ByInd(v).Allowed() {
			value &^= flag
		}
		flag *= 2
	}
	return value
}

func gameSettingsSpellMask454040(p *uint32) {
	if p == nil {
		return
	}
	words := unsafe.Slice(p, 5)
	for i := range words {
		words[i] = 0xFFFFFFFF
	}
	for i := 1; i < server.SpellsMax; i++ {
		id := spell.ID(i)
		spells := &GetServer().S().Spells
		def := spells.DefByInd(id)
		if def.IsValid() && spells.Flags(id)&0x7000000 != 0 && !def.IsEnabled() {
			words[i/32] &^= uint32(1) << uint(i%32)
		}
	}
}
