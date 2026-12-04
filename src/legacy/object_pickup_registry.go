package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

type objectPickupIdentities struct {
	Default      unsafe.Pointer
	Food         unsafe.Pointer
	Use          unsafe.Pointer
	Trap         unsafe.Pointer
	Treasure     unsafe.Pointer
	Armor        unsafe.Pointer
	Weapon       unsafe.Pointer
	Oblivion     unsafe.Pointer
	Potion       unsafe.Pointer
	Gold         unsafe.Pointer
	Ammo         unsafe.Pointer
	SpellBook    unsafe.Pointer
	AbilityBook  unsafe.Pointer
	Crown        unsafe.Pointer
	AudEvent     unsafe.Pointer
	AnkhTradable unsafe.Pointer
}

var (
	PickupDefault_4F31E0 server.PickupFunc
)

func init() {
	server.RegisterObjectPickupResult("DefaultPickup", objectPickupIDs.Default, pickupDefaultCall4F31E0)
	server.RegisterObjectPickupResult("FoodPickup", objectPickupIDs.Food, pickupFoodCall4F3350)
	server.RegisterObjectPickupResult("UsePickup", objectPickupIDs.Use, pickupUseCall4F34D0)
	server.RegisterObjectPickupResult("TrapPickup", objectPickupIDs.Trap, pickupTrapCall4F3510)
	server.RegisterObjectPickupResult("TreasurePickup", objectPickupIDs.Treasure, pickupTreasureCall4F3580)
	server.RegisterObjectPickupResult("ArmorPickup", objectPickupIDs.Armor, armorPickup53E7F0)
	server.RegisterObjectPickupResult("WeaponPickup", objectPickupIDs.Weapon, weaponPickup53A720)
	server.RegisterObjectPickupResult("OblivionPickup", objectPickupIDs.Oblivion, pickupOblivionCall53A9C0)
	server.RegisterObjectPickupResult("PotionPickup", objectPickupIDs.Potion, pickupPotionCall4F37D0)
	server.RegisterObjectPickupResult("GoldPickup", objectPickupIDs.Gold, pickupGoldCall4F3A60)
	server.RegisterObjectPickupResult("AmmoPickup", objectPickupIDs.Ammo, pickupAmmoCall4F3B00)
	server.RegisterObjectPickupResult("SpellBookPickup", objectPickupIDs.SpellBook, pickupSpellBookCall4F3C60)
	server.RegisterObjectPickupResult("AbilityBookPickup", objectPickupIDs.AbilityBook, pickupAbilityBookCall4F3CE0)
	server.RegisterObjectPickupResult("CrownPickup", objectPickupIDs.Crown, func(owner, crown *server.Object, reportPickup, reportEquip int32) int32 {
		return int32(crownPickupCall4F3400(GetServer().S(), owner, crown, reportPickup, reportEquip))
	})
	server.RegisterObjectPickupResult("AudEventPickup", objectPickupIDs.AudEvent, audEventPickupCall4F3D50)
	server.RegisterObjectPickupResult("AnkhTradablePickup", objectPickupIDs.AnkhTradable, pickupAnkhTradableCall4F3DD0)
}

func pickupOblivionCall53A9C0(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return PickupOblivion_53A9C0(owner, item, reportPickup, reportEquip)
}

func pickupFoodCall4F3350(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return PickupFood_4F3350(owner, item, reportPickup, reportEquip)
}

func pickupSpellBookCall4F3C60(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return PickupSpellBook_4F3C60(owner, item, reportPickup, reportEquip)
}

func audEventPickupCall4F3D50(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return PickupAudioEventItem_4F3D50(owner, item, reportPickup, reportEquip)
}

func pickupAnkhTradableCall4F3DD0(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return PickupTradableAnkh_4F3DD0(owner, item, reportPickup, reportEquip)
}

func pickupPotionCall4F37D0(
	owner, potion *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return PickupPotion_4F37D0(owner, potion, reportPickup, reportEquip)
}

func pickupAmmoCall4F3B00(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return PickupAmmo_4F3B00(owner, item, reportPickup, reportEquip)
}

func pickupDefaultCall4F31E0(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return int32(bool2int(PickupDefault_4F31E0(
		owner,
		item,
		int(reportPickup),
		int(reportEquip),
	)))
}

func pickupUseCall4F34D0(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return PickupUseItem_4F34D0(owner, item, reportPickup, reportEquip)
}

func pickupGoldCall4F3A60(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return PickupGold_4F3A60(owner, item, reportPickup, reportEquip)
}

func pickupAbilityBookCall4F3CE0(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return PickupAbilityBook_4F3CE0(owner, item, reportPickup, reportEquip)
}

func pickupTreasureCall4F3580(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return PickupTreasure_4F3580(owner, item, reportPickup, reportEquip)
}

func pickupTrapCall4F3510(
	owner, item *server.Object,
	reportPickup, reportEquip int32,
) int32 {
	return PickupTrap_4F3510(owner, item, reportPickup, reportEquip)
}
