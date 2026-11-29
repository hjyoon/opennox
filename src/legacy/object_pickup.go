package legacy

/*
#include "defs.h"
#include "GAME3_3.h"
#include "GAME4_3.h"
#include "pickup_default_4f31e0.h"
#include "pickup_food_4f3350.h"
#include "pickup_use_4f34d0.h"
#include "pickup_trap_4f3510.h"
#include "pickup_treasure_4f3580.h"
#include "pickup_potion_4f37d0.h"
#include "pickup_gold_4f3a60.h"
#include "pickup_ammo_4f3b00.h"
#include "pickup_spellbook_4f3c60.h"
#include "pickup_abilitybook_4f3ce0.h"
#include "aud_event_pickup_4f3d50.h"
#include "pickup_ankh_tradable_4f3dd0.h"
*/
import "C"
import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_pickupDefault_4F31E0         server.PickupFunc
	Nox_xxx_pickupFood_4F3350            func(*server.Object, *server.Object, int32, int32) int32
	Nox_xxx_pickupUse_4F34D0             func(*server.Object, *server.Object, int32, int32) int32
	Nox_xxx_pickupTrap_4F3510            func(*server.Object, *server.Object, int32, int32) int32
	Nox_xxx_pickupTreasure_4F3580        func(*server.Object, *server.Object, int32, int32) int32
	Nox_objectPickupAudEvent_4F3D50      func(*server.Object, *server.Object, int32, int32) int32
	Nox_xxx_pickupAnkhTradable_4F3DD0    func(*server.Object, *server.Object, int32, int32) int32
	Nox_xxx_pickupOblivion_53A9C0        func(*server.Object, *server.Object, int32, int32) int32
	Nox_xxx_pickupPotion_4F37D0          func(*server.Object, *server.Object, int32, int32) int32
	Nox_xxx_pickupGold_4F3A60            func(*server.Object, *server.Object, int32, int32) int32
	Nox_xxx_pickupAmmo_4F3B00            func(*server.Object, *server.Object, int32, int32) int32
	Nox_xxx_pickupSpellbook_4F3C60       func(*server.Object, *server.Object, int32, int32) int32
	Nox_xxx_pickupAbilitybook_4F3CE0     func(*server.Object, *server.Object, int32, int32) int32
	Nox_xxx_playerClassCanUseItem_57B3D0 func(item *server.Object, cl player.Class) bool
	Sub_57B370                           func(cl object.Class, sub object.SubClass, typ int) byte
)

func init() {
	server.RegisterObjectPickupResult("DefaultPickup", C.nox_xxx_pickupDefault_4F31E0, pickupDefaultCall4F31E0)
	server.RegisterObjectPickupResult("FoodPickup", C.nox_xxx_pickupFood_4F3350, pickupFoodCall4F3350)
	server.RegisterObjectPickupResult("UsePickup", C.nox_xxx_pickupUse_4F34D0, pickupUseCall4F34D0)
	server.RegisterObjectPickupResult("TrapPickup", C.nox_xxx_pickupTrap_4F3510, pickupTrapCall4F3510)
	server.RegisterObjectPickupResult("TreasurePickup", C.nox_xxx_pickupTreasure_4F3580, pickupTreasureCall4F3580)
	server.RegisterObjectPickupResult("ArmorPickup", C.nox_xxx_pickupArmor_53E7F0, func(who, it *server.Object, a3, a4 int32) int32 {
		return int32(armorPickup53E7F0(who, it, C.int(a3), C.int(a4)))
	})
	server.RegisterObjectPickupResult("WeaponPickup", C.sub_53A720, func(who, it *server.Object, a3, a4 int32) int32 {
		return int32(weaponPickup53A720(who, it, C.int(a3), C.int(a4)))
	})
	server.RegisterObjectPickupResult("OblivionPickup", C.nox_xxx_sendMsgOblivionPickup_53A9C0, pickupOblivionCall53A9C0)
	server.RegisterObjectPickupResult("PotionPickup", C.nox_xxx_pickupPotion_4F37D0, pickupPotionCall4F37D0)
	server.RegisterObjectPickupResult("GoldPickup", C.nox_xxx_pickupGold_4F3A60, pickupGoldCall4F3A60)
	server.RegisterObjectPickupResult("AmmoPickup", C.nox_xxx_pickupAmmo_4F3B00, pickupAmmoCall4F3B00)
	server.RegisterObjectPickupResult("SpellBookPickup", C.nox_xxx_pickupSpellbook_4F3C60, pickupSpellBookCall4F3C60)
	server.RegisterObjectPickupResult("AbilityBookPickup", C.nox_xxx_pickupAbilitybook_4F3CE0, pickupAbilityBookCall4F3CE0)
	server.RegisterObjectPickupResult("CrownPickup", C.sub_4F3400, func(who, crown *server.Object, a3, a4 int32) int32 {
		return int32(crownPickupCall4F3400(GetServer().S(), who, crown, a3, a4))
	})
	server.RegisterObjectPickupResult("AudEventPickup", C.nox_objectPickupAudEvent_4F3D50, audEventPickupCall4F3D50)
	server.RegisterObjectPickupResult("AnkhTradablePickup", C.nox_xxx_pickupAnkhTradable_4F3DD0, pickupAnkhTradableCall4F3DD0)
}

//export sub_57B370
func sub_57B370(cl, sub, typ int32) byte {
	return Sub_57B370(object.Class(cl), object.SubClass(sub), int(typ))
}

//export sub_419E10
func sub_419E10(u *nox_object_t, a2 int32) {
	GetServer().S().Players.SetXxx(asObjectS(u), a2)
}

//export sub_419E60
func sub_419E60(u *nox_object_t) int32 {
	return int32(bool2int(GetServer().S().Players.CheckXxx(asObjectS(u))))
}

//export sub_419EA0
func sub_419EA0() int32 {
	return int32(bool2int(GetServer().S().Players.AnyXxx()))
}

//export nox_xxx_playerClassCanUseItem_57B3D0
func nox_xxx_playerClassCanUseItem_57B3D0(item *nox_object_t, cl int8) int32 {
	return int32(bool2int(Nox_xxx_playerClassCanUseItem_57B3D0(asObjectS(item), player.Class(cl))))
}
