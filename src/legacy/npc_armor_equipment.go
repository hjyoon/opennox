package legacy

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

func npcArmorValueNative415C00(item *server.Object) float32 {
	if item == nil || uint32(item.ObjClass)&0x2000000 == 0 {
		return 0
	}
	definition := GetServer().S().Modif.ArmorDefinitionByType_413270(int(item.TypeInd))
	if definition == nil {
		return 0
	}
	value := definition.DamageCoefficientOrArmor
	if item.InitData == nil {
		return value
	}
	effect := item.InitDataModifier().Modifiers[0]
	if effect != nil && effect.Defend.Callback != nil {
		// All stock armor modifiers resolve to the pointer-width-safe callbacks
		// handled here. An unknown ABI32 callback is deliberately not entered on
		// wide targets; keeping the base value is safer than truncating objects.
		itemDurabilityApplyDefendNative4E1560(effect, item, nil, item, nil, &value)
	}
	return value
}

func npcRecalculateArmorNative53E300(owner *server.Object) {
	value := float32(0)
	for item := owner.FirstItem(); item != nil; item = item.NextItem() {
		if uint32(item.ObjClass)&0x2000000 != 0 && item.Flags().Has(object.FlagEquipped) {
			value += npcArmorValueNative415C00(item)
		}
	}
	if float64(value) > 1.0 {
		value = 1
	}
	npcSetArmorValueNative53E300(owner, value)
}

func npcArmorEquipNative53E520(owner, item *server.Object) int {
	if owner == nil || owner.UpdateData == nil {
		return 0
	}
	return npcArmorEquip53E520(owner, item, npcRecalculateArmorNative53E300, npcArmorDequipShieldConflicts53E520)
}

func npcArmorDequipShieldConflicts53E520(owner *server.Object) {
	for weapon := owner.FirstItem(); weapon != nil; {
		next := weapon.NextItem()
		if weapon.Flags().Has(object.FlagEquipped) && uint32(weapon.ObjClass)&0x1001000 != 0 &&
			GetServer().S().Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(weapon)&shieldConflictingWeaponMask != 0 {
			npcWeaponDequipNative53A030(owner, weapon)
		}
		weapon = next
	}
}
