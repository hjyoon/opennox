package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

func playerDequipWeapon53A140(owner, item *server.Object, report, broadcast int32) int {
	return playerDequipWeaponInWorld53A140(nil, owner, item, report, broadcast)
}

func playerDequipWeaponInWorld53A140(world *server.Server, owner, item *server.Object, report, broadcast int32) int {
	if owner == nil || item == nil {
		return 0
	}
	if world == nil {
		world = GetServer().S()
	}
	flags := world.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(item)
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
	if update.State == server.PlayerStateAttack {
		Nox_xxx_playerSetState_4FA020(owner, server.PlayerStateIdle)
	}
	if update.EquippedWeapon == nil || update.EquippedWeapon != item && flags != 2 {
		return 0
	}
	if flags&0xC != 0 {
		dequipEquippedQuiverInWorld53A0F0(world, owner, report, broadcast)
	}
	world.Spells.Dur.ItemCancelDurSpells4FEB60(owner, item)
	if flags == 2 {
		item.ObjFlags &^= object.FlagEquipped
		update.Player.WeaponEquip &^= 2
		reportEquipmentRemovalInWorld(world, update, item, item, report, broadcast)
	} else if equipped := update.EquippedWeapon; equipped != nil {
		equipped.ObjFlags &^= object.FlagEquipped
		update.Player.WeaponEquip &^= world.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(equipped)
		reportEquipmentRemovalInWorld(world, update, equipped, item, report, broadcast)
		update.EquippedWeapon = nil
	}
	Nox_xxx_itemApplyDisengageEffect_4F3030(item, owner)
	return 1
}

func isInventoryShield(item *server.Object) bool {
	return item.Class().Has(object.ClassArmor) && equipmentArmorFlags(item)&0x3000000 != 0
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
	if GetServer().S().Abils.AbilityEffectActiveFlag_4FC3E0(owner, server.Ability(2)) != 0 ||
		GetServer().S().Abils.AbilityEffectActiveFlag_4FC3E0(owner, server.Ability(1)) != 0 {
		return 0
	}
	if !PlayerClassCanUseItem_57B3D0(item, update.Player.PlayerClass()) {
		return rejectEquipment(owner, "weapon.c:WeaponEquipClassFail", playSound)
	}
	if playerCheckStrengthCall4F3180(owner, item) == 0 {
		return rejectEquipment(owner, "weapon.c:WeaponEquipStrengthFail", playSound)
	}
	if !inventoryHasEquipment(owner, item) {
		return 0
	}
	if update.State == server.PlayerStateAttack {
		Nox_xxx_playerSetState_4FA020(owner, server.PlayerStateIdle)
	}
	if flags == 2 {
		if update.Player.WeaponEquip&0xC == 0 && equipFirstInventoryBow_53A680(owner) == 0 {
			return rejectEquipment(owner, "weapon.c:BowNotFound", playSound)
		}
		dequipEquippedQuiver53A0F0(owner, 1, 1)
	}
	twoHanded := flags&shieldConflictingWeaponMask != 0
	if equipped := update.EquippedWeapon; equipped != nil && flags != 2 && playerDequipWeapon53A140(owner, equipped, 1, 1) == 0 {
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
	use := item.UseData
	if use.Ptr == nil {
		return
	}
	switch {
	case item.Class().Has(object.ClassWand) && uint32(item.ObjSubClass)&0x47f0000 != 0:
		wand := use.AsWand()
		Nox_xxx_netReportCharges_4D82B0(update.Player.PlayerInd, item, wand.Charge, wand.MaxCharge)
	case item.Class().Has(object.ClassWeapon):
		if flags&uint32(object.WeaponQuiver|object.WeaponShuriken) != 0 {
			ammo := use.AsAmmo()
			Nox_xxx_netReportCharges_4D82B0(update.Player.PlayerInd, item, ammo.RemainingCharges, ammo.CapacityOrReloadCount)
		} else if flags&uint32(object.WeaponBow|object.WeaponCrossbow) != 0 {
			use.AsBow().ReloadCount = 0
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
	update.UnarmedAttackAnimationWord &^= 0xff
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
// inventory and update-data reference native-width. MonsterUpdateData.EquippedWeaponPE32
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
	update.UnarmedAttackAnimationWord &^= 0xff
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
	if objectNPCWeaponEquipFlags(item)&shieldConflictingWeaponMask != 0 {
		dequipEquippedShields53A3D0(owner)
	}
	return 1
}

func dequipEquippedQuiver53A0F0(owner *server.Object, report, broadcast int32) {
	dequipEquippedQuiverInWorld53A0F0(nil, owner, report, broadcast)
}

func dequipEquippedQuiverInWorld53A0F0(world *server.Server, owner *server.Object, report, broadcast int32) {
	if owner == nil {
		return
	}
	for item := owner.InvFirstItem; item != nil; item = item.InvNextItem {
		if !item.Flags().Has(object.FlagEquipped) {
			continue
		}
		if world == nil {
			world = GetServer().S()
		}
		if world.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(item) == 2 {
			playerDequipWeaponInWorld53A140(world, owner, item, report, broadcast)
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
			playerArmorDequip53E430(owner, item, 1, 1)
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

func equipNextShuriken_539FB0(owner *server.Object) int32 {
	return equipFirstInventoryWeapon(owner, func(flags uint32) bool { return flags == 128 })
}

func equipFirstInventoryBow_53A680(owner *server.Object) int32 {
	return equipFirstInventoryWeapon(owner, func(flags uint32) bool { return flags&0xC != 0 })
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
