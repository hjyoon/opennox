package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

const npcArmorSpecialFlag53E520 = object.Flags(0x10000000)

func recalculateEquipmentArmor53E300(owner *server.Object) {
	// The original double at 0x583978 (581450 + 9512) is 1.0.
	value := server.EquippedArmorValue53E300(owner, itemDefendNative415C00, 1)
	npcSetArmorValueNative53E300(owner, value)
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
		if item.Flags().Has(object.FlagEquipped) && item.ObjClass.HasAny(equipmentWeaponClasses) &&
			uint32(equipmentWeaponFlags(item))&shieldConflictingWeaponMask != 0 {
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
	equipped := objectFieldSameArmor53E7B0(owner, item)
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

func npcSetArmorValueNative53E300(owner *server.Object, value float32) {
	if owner == nil || owner.UpdateData == nil {
		return
	}
	if owner.Class().Has(object.ClassPlayer) {
		*(*float32)(unsafe.Pointer(&owner.UpdateDataPlayer().ArmorAbsorptionBits)) = value
		return
	}
	if owner.Class().Has(object.ClassMonster) {
		*(*float32)(unsafe.Pointer(&owner.UpdateDataMonster().ArmorAbsorptionBits)) = value
	}
}

func npcArmorDequip53E3A0(owner, item *server.Object, recalculate func(*server.Object)) int {
	if owner == nil || item == nil || uint32(item.ObjClass)&0x2000000 == 0 ||
		!item.Flags().Has(object.FlagEquipped) {
		return 0
	}
	found := false
	for candidate := owner.FirstItem(); candidate != nil; candidate = candidate.NextItem() {
		if candidate == item {
			found = true
			break
		}
	}
	if !found {
		return 0
	}
	item.ObjFlags &^= object.FlagEquipped
	if uint8(owner.ObjSubClass)&0x10 != 0 {
		owner.SetNPCItemEquipFlags(item, false, objectNPCWeaponEquipFlags, objectNPCArmorEquipFlags)
	}
	item.ObjFlags &^= npcArmorSpecialFlag53E520
	recalculate(owner)
	Nox_xxx_itemApplyDisengageEffect_4F3030(item, owner)
	return 1
}

func npcArmorEquip53E520(owner, item *server.Object, recalculate, dequipConflicts func(*server.Object)) int {
	if owner == nil || item == nil ||
		uint32(item.ObjClass)&0x2000000 == 0 || item.Flags().Has(object.FlagEquipped) {
		return 0
	}
	found := false
	for candidate := owner.FirstItem(); candidate != nil; candidate = candidate.NextItem() {
		if candidate == item {
			found = true
			break
		}
	}
	if !found {
		return 0
	}
	for equipped := owner.FirstItem(); equipped != nil; equipped = equipped.NextItem() {
		if equipped != item && uint32(equipped.ObjClass)&0x2000000 != 0 &&
			equipped.Flags().Has(object.FlagEquipped) && equipped.ObjSubClass == item.ObjSubClass {
			npcArmorDequip53E3A0(owner, equipped, recalculate)
			break
		}
	}
	item.ObjFlags |= object.FlagEquipped
	if uint8(owner.ObjSubClass)&0x10 != 0 {
		owner.SetNPCItemEquipFlags(item, true, objectNPCWeaponEquipFlags, objectNPCArmorEquipFlags)
	}
	if GetServer().S().Armor.Nox_xxx_unitArmorInventoryEquipFlags_415C70(item)&0xC0D != 0 {
		item.ObjFlags |= npcArmorSpecialFlag53E520
	}
	recalculate(owner)
	Nox_xxx_itemApplyEngageEffect_4F2FF0(item, owner)
	if uint8(item.ObjSubClass)&2 != 0 {
		dequipConflicts(owner)
	}
	return 1
}

func objectFieldSameArmor53E7B0(owner, item *server.Object) *server.Object {
	for it := owner.InvFirstItem; it != nil; it = it.InvNextItem {
		if uint32(it.ObjFlags)&0x100 != 0 && uint32(it.ObjClass)&0x2000000 != 0 && it.ObjSubClass == item.ObjSubClass {
			return it
		}
	}
	return nil
}

func armorAutoDropAllowed53E2D0(item *server.Object) bool {
	return !item.ObjClass.Has(object.ClassArmor) || equipmentArmorFlags(item)&0xC0D == 0
}
