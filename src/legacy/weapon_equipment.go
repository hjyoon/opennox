package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

func playerDequipWeapon53A140(owner, item *server.Object, report, broadcast int32) int {
	return playerDequipWeapon(owner, item, report, broadcast, false)
}

func playerDequipWeapon(owner, item *server.Object, report, broadcast int32, replacingWithTwoHanded bool) int {
	if owner == nil || item == nil {
		return 0
	}
	flags := uint32(equipmentWeaponFlags(item))
	if owner.Class().Has(object.ClassMonster) {
		return npcWeaponDequipNative53A030(owner, item)
	}
	if !owner.Class().Has(object.ClassPlayer) || !item.Class().HasAny(equipmentWeaponClasses) {
		return 0
	}
	update := owner.UpdateDataPlayer()
	if update == nil || update.Player == nil {
		return 0
	}
	if update.State == server.PlayerState1 {
		Nox_xxx_playerSetState_4FA020(owner, server.PlayerState13)
	}
	if update.EquippedWeapon == nil || update.EquippedWeapon != item && flags != 2 {
		return 0
	}
	if flags&0xC != 0 {
		dequipEquippedQuiver53A0F0(owner, report, broadcast)
	}
	world := GetServer().S()
	world.Spells.Dur.ItemCancelDurSpells4FEB60(owner, item)
	if flags == 2 {
		item.ObjFlags &^= object.FlagEquipped
		update.Player.WeaponEquip &^= 2
		reportEquipmentRemoval(update, item, item, report, broadcast)
	} else if equipped := update.EquippedWeapon; equipped != nil {
		equipped.ObjFlags &^= object.FlagEquipped
		update.Player.WeaponEquip &^= uint32(equipmentWeaponFlags(equipped))
		reportEquipmentRemoval(update, equipped, item, report, broadcast)
		update.EquippedWeapon = nil
	}
	Nox_xxx_itemApplyDisengageEffect_4F3030(item, owner)
	if flags != 2 && !replacingWithTwoHanded && Get_gameex_flags()&2 != 0 {
		restoreGameExShield(world, owner, update)
	}
	return 1
}

func isInventoryShield(item *server.Object) bool {
	return item.Class().Has(object.ClassArmor) && equipmentArmorFlags(item)&0x3000000 != 0
}

func restoreGameExShield(world *server.Server, owner *server.Object, update *server.PlayerUpdateData) {
	if owner.Flags().HasAny(object.FlagDead | object.FlagDestroyed) {
		return
	}
	secondary := world.SecondaryWeapon53AB90(owner)
	if secondary != nil && inventoryHasEquipment(owner, secondary) && equipmentWeaponFlags(secondary)&shieldConflictingWeaponMask != 0 {
		return
	}
	remembered := owner.TakeAutoShield()
	var shield *server.Object
	for item := owner.InvFirstItem; item != nil; item = item.InvNextItem {
		if !isInventoryShield(item) || item.Flags().Has(object.FlagDestroyed) {
			continue
		}
		if item.Flags().Has(object.FlagEquipped) {
			return
		}
		if (shield == nil || item == remembered) &&
			Nox_xxx_playerClassCanUseItem_57B3D0(item, update.Player.PlayerClass()) &&
			playerCheckStrengthCall4F3180(owner, item) != 0 {
			shield = item
		}
	}
	if shield != nil {
		Nox_xxx_playerTryEquip_4F2F70(owner, shield)
	}
}

func playerEquipWeapon53A420(owner, item *server.Object, report int32, playSound bool) int {
	if owner == nil || item == nil {
		return 0
	}
	flags := uint32(equipmentWeaponFlags(item))
	if !item.Class().HasAny(equipmentWeaponClasses) || item.Flags().Has(object.FlagEquipped) {
		return 0
	}
	if owner.Class().Has(object.ClassMonster) {
		return npcWeaponEquipNative53A2C0(owner, item)
	}
	if !owner.Class().Has(object.ClassPlayer) {
		return 0
	}
	update := owner.UpdateDataPlayer()
	if update == nil || update.Player == nil {
		return 0
	}
	if GetServer().S().Abils.ActiveValue4FC3E0(owner, server.Ability(2)) != 0 ||
		GetServer().S().Abils.ActiveValue4FC3E0(owner, server.Ability(1)) != 0 {
		return 0
	}
	if !Nox_xxx_playerClassCanUseItem_57B3D0(item, update.Player.PlayerClass()) {
		return rejectEquipment(owner, "weapon.c:WeaponEquipClassFail", playSound)
	}
	if playerCheckStrengthCall4F3180(owner, item) == 0 {
		return rejectEquipment(owner, "weapon.c:WeaponEquipStrengthFail", playSound)
	}
	if !inventoryHasEquipment(owner, item) {
		return 0
	}
	if update.State == server.PlayerState1 {
		Nox_xxx_playerSetState_4FA020(owner, server.PlayerState13)
	}
	if flags == 2 {
		if update.Player.WeaponEquip&0xC == 0 && equipFirstInventoryWeapon(owner, func(flags uint32) bool { return flags&0xC != 0 }) == 0 {
			return rejectEquipment(owner, "weapon.c:BowNotFound", playSound)
		}
		dequipEquippedQuiver53A0F0(owner, 1, 1)
	}
	twoHanded := flags&shieldConflictingWeaponMask != 0
	if equipped := update.EquippedWeapon; equipped != nil && flags != 2 && playerDequipWeapon(owner, equipped, 1, 1, twoHanded) == 0 {
		return 0
	}
	item.ObjFlags |= object.FlagEquipped
	update.Player.WeaponEquip |= flags
	reportEquipmentEquip4D8540(int32(update.Player.PlayerInd), item, report)
	if flags != 2 {
		update.EquippedWeapon = item
	}
	reportEquippedWeaponCharges(update, item, flags)
	Nox_xxx_itemApplyEngageEffect_4F2FF0(item, owner)
	if twoHanded {
		dequipEquippedShields53A3D0(owner)
	}
	return 1
}

func reportEquippedWeaponCharges(update *server.PlayerUpdateData, item *server.Object, flags uint32) {
	data := item.UseData.Ptr
	if data == nil {
		return
	}
	switch {
	case item.Class().Has(object.ClassWand) && uint32(item.ObjSubClass)&0x47f0000 != 0:
		wand := (*server.WandUseData)(data)
		Nox_xxx_netReportCharges_4D82B0(update.Player.PlayerInd, item, wand.Charge, wand.MaxCharge)
	case item.Class().Has(object.ClassWeapon):
		ammo := (*server.AmmoUseData)(data)
		if flags&0x82 != 0 {
			Nox_xxx_netReportCharges_4D82B0(update.Player.PlayerInd, item, ammo.Charge1, ammo.Charge0)
		} else if flags&0xC != 0 {
			ammo.Charge0 = 0
		}
	}
}

func npcWeaponDequipNative53A030(owner, item *server.Object) int {
	if owner == nil || !npcWeaponDequipItemEligible53A030(item) {
		return 0
	}
	found := false
	for it := owner.InvFirstItem; it != nil; it = it.InvNextItem {
		if it == item {
			found = true
			break
		}
	}
	if !found || owner.UpdateData == nil {
		return 0
	}
	update := owner.UpdateDataMonster()
	update.Field517 &^= 0xff
	item.ObjFlags &^= object.Flags(0x100)
	if uint32(owner.ObjSubClass)&0x10 != 0 {
		owner.SetNPCItemEquipFlags(item, false, objectNPCWeaponEquipFlags, objectNPCArmorEquipFlags)
	}
	if uint32(item.ObjSubClass)&0xC != 0 {
		dequipEquippedQuiver53A0F0(owner, 1, 1)
	}
	if uint32(item.ObjSubClass)&2 == 0 {
		owner.SetNPCWeaponForMeleeUpdate532130(update, nil)
	}
	Nox_xxx_itemApplyDisengageEffect_4F3030(item, owner)
	GetServer().S().Spells.Dur.ItemCancelDurSpells4FEB60(owner, item)
	return 1
}

// npcWeaponEquipNative53A2C0 restores GAME.EXE 0053A2C0 while keeping every
// inventory and update-data reference native-width. MonsterUpdateData.Field516
// remains an ABI32 compatibility word; the native weapon association follows
// its exact cached update record and survives live-data changes.
func npcWeaponEquipNative53A2C0(owner, item *server.Object) int {
	if owner == nil || item == nil || owner.UpdateData == nil ||
		!owner.Class().Has(object.ClassMonster) ||
		uint32(item.ObjClass)&0x1001000 == 0 ||
		item.Flags().Has(object.FlagEquipped) {
		return 0
	}
	found := false
	for it := owner.InvFirstItem; it != nil; it = it.InvNextItem {
		if it == item {
			found = true
			break
		}
	}
	if !found {
		return 0
	}

	update := owner.UpdateDataMonster()
	update.Field517 &^= 0xff
	if uint32(item.ObjSubClass)&0xC == 0 {
		dequipEquippedQuiver53A0F0(owner, 1, 1)
	}
	// Original 0053A330 reloads after quiver-dequip callbacks.
	newSubclass := uint32(item.ObjSubClass)
	if newSubclass&2 == 0 {
		for equipped := owner.InvFirstItem; equipped != nil; equipped = equipped.InvNextItem {
			if !equipped.Flags().Has(object.FlagEquipped) ||
				uint32(equipped.ObjClass)&0x1001000 == 0 ||
				newSubclass&0xC != 0 && uint32(equipped.ObjSubClass)&2 != 0 {
				continue
			}
			npcWeaponDequipNative53A030(owner, equipped)
			break
		}
	}

	item.ObjFlags |= object.FlagEquipped
	if uint32(owner.ObjSubClass)&0x10 != 0 {
		owner.SetNPCItemEquipFlags(item, true, objectNPCWeaponEquipFlags, objectNPCArmorEquipFlags)
	}
	// Original 0053A390 rereads the subclass after appearance/dequip callbacks.
	if uint32(item.ObjSubClass)&2 == 0 {
		owner.SetNPCWeaponForMeleeUpdate532130(update, item)
	}
	Nox_xxx_itemApplyEngageEffect_4F2FF0(item, owner)
	if objectNPCWeaponEquipFlags(item)&0x7FFE40C != 0 {
		dequipEquippedShields53A3D0(owner)
	}
	return 1
}

func dequipEquippedQuiver53A0F0(owner *server.Object, report, broadcast int32) {
	if owner == nil {
		return
	}
	for item := owner.InvFirstItem; item != nil; item = item.InvNextItem {
		if item.Flags().Has(object.FlagEquipped) && equipmentWeaponFlags(item) == 2 {
			playerDequipWeapon53A140(owner, item, report, broadcast)
			return
		}
	}
}

func dequipEquippedShields53A3D0(owner *server.Object) {
	if owner == nil {
		return
	}
	for item := owner.InvFirstItem; item != nil; item = item.InvNextItem {
		if item.Flags().Has(object.FlagEquipped) && isInventoryShield(item) {
			if playerArmorDequip53E430(owner, item, 1, 1) != 0 &&
				owner.Class().Has(object.ClassPlayer) && Get_gameex_flags()&2 != 0 {
				owner.RememberAutoShield(item)
			}
		}
	}
}

func playerEquipWeaponNativeCall53A420(owner, item *server.Object) int {
	return playerEquipWeapon53A420(owner, item, 1, true)
}

func npcWeaponDequipItemEligible53A030(item *server.Object) bool {
	return item != nil &&
		uint32(item.ObjClass)&0x1001000 != 0 &&
		item.ObjFlags.Has(object.FlagEquipped)
}

func reloadPlayerQuiver(owner *server.Object) int32 {
	return equipFirstInventoryWeapon(owner, func(flags uint32) bool { return flags == 2 })
}

func equipNextShuriken(owner *server.Object) int32 {
	return equipFirstInventoryWeapon(owner, func(flags uint32) bool { return flags == 128 })
}

func equipFirstInventoryWeapon(owner *server.Object, matches func(uint32) bool) int32 {
	if owner == nil {
		return 0
	}
	for item := owner.InvFirstItem; item != nil; item = item.InvNextItem {
		flags := uint32(equipmentWeaponFlags(item))
		if matches(flags) {
			return int32(playerEquipWeaponNativeCall53A420(owner, item))
		}
	}
	return 0
}
