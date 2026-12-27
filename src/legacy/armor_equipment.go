package legacy

import (
	"math"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

func recalculateEquipmentArmor53E300(owner *server.Object) {
	recalculateArmorValue53E300(owner, itemDefendNative415C00)
}

func recalculateArmorValue53E300(owner *server.Object, defense func(*server.Object) float64) {
	// The original double at 0x583978 (581450 + 9512) is 1.0.
	value := server.EquippedArmorValue53E300(owner, defense, 1)
	if owner.UpdateData == nil {
		return
	}
	bits := math.Float32bits(value)
	switch {
	case owner.Class().Has(object.ClassPlayer):
		owner.UpdateDataPlayer().ArmorAbsorptionBits = bits
	case owner.Class().Has(object.ClassMonster):
		owner.UpdateDataMonster().ArmorAbsorptionBits = bits
	}
}

func playerArmorDequip53E430(owner, item *server.Object, report, broadcast int32) int {
	if !item.ObjClass.Has(object.ClassArmor) || !item.Flags().Has(object.FlagEquipped) {
		return 0
	}
	if owner.ObjClass.Has(object.ClassMonster) {
		return npcArmorDequip53E3A0(owner, item, recalculateEquipmentArmor53E300)
	}
	if !owner.ObjClass.Has(object.ClassPlayer) || !inventoryHasEquipment(owner, item) {
		return 0
	}
	update := owner.UpdateDataPlayer()
	if update == nil || update.Player == nil {
		return 0
	}
	item.ObjFlags &^= object.FlagNoAutoDrop | object.FlagEquipped
	update.Player.ArmorEquip &^= uint32(equipmentArmorFlags(item))
	reportEquipmentRemoval(update, item, item, report, broadcast)
	recalculateEquipmentArmor53E300(owner)
	Nox_xxx_itemApplyDisengageEffect_4F3030(item, owner)
	if uint32(item.ObjSubClass)&2 != 0 && update.State >= server.PlayerStateRaiseShield && update.State <= server.PlayerStateLowerShield {
		Nox_xxx_playerSetState_4FA020(owner, server.PlayerStateIdle)
	}
	return 1
}

func dequipShieldConflictingWeapons53E600(owner *server.Object) {
	if owner == nil {
		return
	}
	for item := owner.InvFirstItem; item != nil; item = item.InvNextItem {
		if item.Flags().Has(object.FlagEquipped) && item.ObjClass.HasAny(object.ClassWeapon|object.ClassWand) &&
			equipmentWeaponFlags(item)&shieldConflictingWeaponMask != 0 {
			playerDequipWeapon53A140(owner, item, 1, 1)
		}
	}
}

func playerArmorEquip53E650(owner, item *server.Object, report int32, playSound bool) int {
	if !item.ObjClass.Has(object.ClassArmor) || item.Flags().Has(object.FlagEquipped) {
		return 0
	}
	if owner.ObjClass.Has(object.ClassMonster) {
		return npcArmorEquip53E520(owner, item, recalculateEquipmentArmor53E300, dequipShieldConflictingWeapons53E600)
	}
	if !owner.ObjClass.Has(object.ClassPlayer) {
		return 0
	}
	update := owner.UpdateDataPlayer()
	if update == nil || update.Player == nil {
		return 0
	}
	equipped := findEquippedArmorOfSameSubclass_53E7B0(owner, item)
	if !PlayerClassCanUseItem_57B3D0(item, update.Player.PlayerClass()) {
		return rejectEquipment(owner, "armor.c:ArmorEquipClassFail", playSound)
	}
	if playerCheckStrengthCall4F3180(owner, item) == 0 {
		return rejectEquipment(owner, "armor.c:ArmorEquipStrengthFail", playSound)
	}
	if equipped != nil {
		playerArmorDequip53E430(owner, equipped, 1, 1)
	}
	item.ObjFlags |= object.FlagEquipped
	player := update.Player
	flags := uint32(equipmentArmorFlags(item))
	player.ArmorEquip |= flags
	reportEquipmentEquip4D8540(int32(update.Player.PlayerInd), item, report)
	if !armorAutoDropAllowed53E2D0(item) {
		item.ObjFlags |= object.FlagNoAutoDrop
	}
	recalculateEquipmentArmor53E300(owner)
	Nox_xxx_itemApplyEngageEffect_4F2FF0(item, owner)
	if uint32(item.ObjSubClass)&2 != 0 {
		dequipShieldConflictingWeapons53E600(owner)
	}
	return 1
}

func npcArmorEquipNative53E520(owner, item *server.Object) int {
	if owner == nil || owner.UpdateData == nil {
		return 0
	}
	return npcArmorEquip53E520(owner, item, recalculateNPCArmor53E300, dequipShieldConflictingWeapons53E600)
}

func recalculateNPCArmor53E300(owner *server.Object) {
	allowForeign := legacyItemDurabilityDefendSupported4E1560()
	recalculateArmorValue53E300(owner, func(item *server.Object) float64 {
		return itemArmorValue415C00(item, allowForeign)
	})
}

func npcArmorDequip53E3A0(owner, item *server.Object, recalculate func(*server.Object)) int {
	if owner == nil || item == nil || !item.ObjClass.Has(object.ClassArmor) ||
		!item.Flags().Has(object.FlagEquipped) || !inventoryHasEquipment(owner, item) {
		return 0
	}
	item.ObjFlags &^= object.FlagEquipped
	if uint8(owner.ObjSubClass)&0x10 != 0 {
		owner.SetNPCItemEquipFlags(item, false, objectNPCWeaponEquipFlags, objectNPCArmorEquipFlags)
	}
	item.ObjFlags &^= object.FlagNoAutoDrop
	recalculate(owner)
	Nox_xxx_itemApplyDisengageEffect_4F3030(item, owner)
	return 1
}

func npcArmorEquip53E520(owner, item *server.Object, recalculate, dequipConflicts func(*server.Object)) int {
	if owner == nil || item == nil || !item.ObjClass.Has(object.ClassArmor) ||
		item.Flags().Has(object.FlagEquipped) || !inventoryHasEquipment(owner, item) {
		return 0
	}
	if equipped := findEquippedArmorOfSameSubclass_53E7B0(owner, item); equipped != nil {
		npcArmorDequip53E3A0(owner, equipped, recalculate)
	}
	item.ObjFlags |= object.FlagEquipped
	if uint8(owner.ObjSubClass)&0x10 != 0 {
		owner.SetNPCItemEquipFlags(item, true, objectNPCWeaponEquipFlags, objectNPCArmorEquipFlags)
	}
	if !armorAutoDropAllowed53E2D0(item) {
		item.ObjFlags |= object.FlagNoAutoDrop
	}
	recalculate(owner)
	Nox_xxx_itemApplyEngageEffect_4F2FF0(item, owner)
	if uint8(item.ObjSubClass)&2 != 0 {
		dequipConflicts(owner)
	}
	return 1
}

func findEquippedArmorOfSameSubclass_53E7B0(owner, item *server.Object) *server.Object {
	for it := owner.InvFirstItem; it != nil; it = it.InvNextItem {
		if it.Flags().Has(object.FlagEquipped) && it.ObjClass.Has(object.ClassArmor) && it.ObjSubClass == item.ObjSubClass {
			return it
		}
	}
	return nil
}

func armorAutoDropAllowed53E2D0(item *server.Object) bool {
	return !item.ObjClass.Has(object.ClassArmor) || equipmentArmorFlags(item)&0xC0D == 0
}
