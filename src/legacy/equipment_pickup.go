package legacy

import (
	"github.com/opennox/libs/object"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func PickupWeapon_53A720(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	return weaponPickup53A720(owner, item, reportPickup, reportEquip)
}

func equipmentPickupRulesAllowed() bool {
	return !noxflags.HasGame(noxflags.GameModeCoop | noxflags.GameModeQuest)
}

func weaponPickup53A720(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	if owner == nil || item == nil {
		return 0
	}
	world := GetServer().S()
	if owner.ObjClass.Has(object.ClassPlayer) && noxflags.HasGame(noxflags.GameModeQuest) &&
		uint32(item.ObjSubClass)&0x200000 != 0 {
		limit := server.X87TruncateSignedDWORD419A70(float32(world.Balance.Float("ForceOfNatureStaffLimit")))
		if Nox_xxx_inventoryCountObjects_4E7D30(owner, int32(item.TypeInd)) >= limit {
			world.NetPriMsgToPlayer(owner, "pickup.c:MaxSameItem", 0)
			world.Audio.EventObj(925, owner, 0, 0)
			return 0
		}
	}
	if equipmentPickupRulesAllowed() && ServerSettingFlagEnabled_409F40(ServerRuleItemRespawn) != 0 {
		duplicate := uint32(item.ObjSubClass)&0x82 == 0 && InventoryContainsEquivalentItem_4E7EC0(owner, item) != 0
		if uint32(item.ObjSubClass)&0x40 != 0 {
			for owned := owner.OwnedFirst; owned != nil; owned = owned.OwnedNext {
				if owned.ObjClass.Has(object.ClassWeapon) && uint32(owned.ObjSubClass)&0x40 != 0 {
					duplicate = true
					break
				}
			}
		}
		if duplicate {
			if owner.ObjClass.Has(object.ClassPlayer) {
				rejectEquipment(owner, "weapon.c:CannotPickupDuplicateWeapon", true)
			}
			return 0
		}
	}
	if equipmentPickupRulesAllowed() && owner.ObjClass.Has(object.ClassPlayer) {
		update := owner.UpdateDataPlayer()
		if update != nil && update.Player != nil && !PlayerClassCanUseItem_57B3D0(item, update.Player.PlayerClass()) {
			return int32(rejectEquipment(owner, "weapon.c:WeaponEquipClassFail", true))
		}
	}
	if pickupDefaultCall4F31E0(owner, item, reportPickup, reportEquip) != 1 {
		return 0
	}

	if owner.ObjClass.Has(object.ClassPlayer) {
		update := owner.UpdateDataPlayer()
		if update != nil && update.Player != nil {
			equipped := 0
			if update.EquippedWeapon == nil && !world.Players.IsPlayerSaveLoading_419E60(owner) &&
				int32(world.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(item)) != 2 {
				equipped = playerEquipWeapon53A420(owner, item, reportEquip, false)
			}
			if !world.Players.IsPlayerSaveLoading_419E60(owner) && int32(world.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(item)) == 2 &&
				update.Player.WeaponEquip&0xC != 0 && update.Player.WeaponEquip&2 == 0 {
				equipped = playerEquipWeapon53A420(owner, item, reportEquip, false)
			}
			if equipped == 0 {
				reportPickedWeaponCharges(update.Player.PlayerInd, item)
			}
		}
	}
	world.WeaponPickupSound53A6C0(owner, item)
	world.DecayRemove5116F0(item)
	return 1
}

func reportPickedWeaponCharges(player byte, item *server.Object) {
	data := item.UseData.Ptr
	if data == nil {
		return
	}
	switch {
	case item.ObjClass.Has(object.ClassWand) && uint32(item.ObjSubClass)&0x47f0000 != 0:
		wand := (*server.WandUseData)(data)
		Nox_xxx_netReportCharges_4D82B0(player, item, wand.Charge, wand.MaxCharge)
	case item.ObjClass.Has(object.ClassWeapon) && uint32(item.ObjSubClass)&0x82 != 0:
		ammo := (*server.AmmoUseData)(data)
		Nox_xxx_netReportCharges_4D82B0(player, item, ammo.RemainingCharges, ammo.CapacityOrReloadCount)
	}
}

const armorPickupLegacyBase = 0x5D4594

func armorPickup53E7F0(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
	world := GetServer().S()
	shoes := memmap.PtrUint32(armorPickupLegacyBase, 2488712)
	robe := memmap.PtrUint32(armorPickupLegacyBase, 2488716)
	if *shoes == 0 {
		*shoes = uint32(world.Types.IndByID("StreetSneakers"))
		*robe = uint32(world.Types.IndByID("WizardRobe"))
		legacyWords.equipmentWoodenShieldType_833F24 = legacyUint32(world.Types.IndByID("WoodenShield"))
		legacyWords.equipmentSteelShieldType_833F28 = legacyUint32(world.Types.IndByID("SteelShield"))
	}
	if equipmentPickupRulesAllowed() && ServerSettingFlagEnabled_409F40(ServerRuleItemRespawn) != 0 && InventoryContainsEquivalentItem_4E7EC0(owner, item) != 0 {
		return int32(rejectEquipment(owner, "armor.c:CannotPickupDuplicateArmor", true))
	}
	if equipmentPickupRulesAllowed() && owner.ObjClass.Has(object.ClassPlayer) {
		update := owner.UpdateDataPlayer()
		if update != nil && update.Player != nil && !PlayerClassCanUseItem_57B3D0(item, update.Player.PlayerClass()) {
			return int32(rejectEquipment(owner, "armor.c:ArmorEquipClassFail", true))
		}
	}
	if pickupDefaultCall4F31E0(owner, item, reportPickup, reportEquip) != 1 {
		return 0
	}
	if owner.ObjClass.Has(object.ClassPlayer) {
		equipped := objectFieldSameArmor53E7B0(owner, item)
		update := owner.UpdateDataPlayer()
		if !world.Players.IsPlayerSaveLoading_419E60(owner) && shouldEquipPickedArmor53E7F0(item, equipped, update) {
			playerArmorEquip53E650(owner, item, reportEquip, false)
		}
	}
	world.ArmorPickupSound53E7F0(owner, item)
	world.DecayRemove5116F0(item)
	return 1
}

func armorHasModifiers(item *server.Object) bool {
	if item.InitData == nil {
		return false
	}
	for _, modifier := range item.InitDataModifier().Modifiers {
		if modifier != nil {
			return true
		}
	}
	return false
}

func shouldEquipPickedArmor53E7F0(item, equipped *server.Object, update *server.PlayerUpdateData) bool {
	wooden := uint32(legacyWords.equipmentWoodenShieldType_833F24)
	steel := uint32(legacyWords.equipmentSteelShieldType_833F28)
	robe := memmap.Uint32(armorPickupLegacyBase, 2488716)
	shoes := memmap.Uint32(armorPickupLegacyBase, 2488712)
	if equipped != nil {
		switch uint32(equipped.TypeInd) {
		case robe:
			return !armorHasModifiers(equipped)
		case wooden, steel, shoes:
		default:
			return false
		}
	}
	if uint32(item.ObjSubClass)&2 == 0 {
		return true
	}
	if equipped == nil {
		return update == nil || update.EquippedWeapon == nil ||
			uint32(update.EquippedWeapon.ObjSubClass)&shieldConflictingWeaponMask == 0
	}
	switch uint32(equipped.TypeInd) {
	case wooden:
		return !armorHasModifiers(equipped)
	case steel:
		switch uint32(item.TypeInd) {
		case wooden:
			return !armorHasModifiers(equipped) && armorHasModifiers(item)
		case steel:
			return !armorHasModifiers(equipped)
		}
	}
	return false
}
