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
)

var objectPickupIDs = objectPickupIdentities{
	Default:      C.nox_xxx_pickupDefault_4F31E0,
	Food:         C.nox_xxx_pickupFood_4F3350,
	Use:          C.nox_xxx_pickupUse_4F34D0,
	Trap:         C.nox_xxx_pickupTrap_4F3510,
	Treasure:     C.nox_xxx_pickupTreasure_4F3580,
	Armor:        C.nox_xxx_pickupArmor_53E7F0,
	Weapon:       C.sub_53A720,
	Oblivion:     C.nox_xxx_sendMsgOblivionPickup_53A9C0,
	Potion:       C.nox_xxx_pickupPotion_4F37D0,
	Gold:         C.nox_xxx_pickupGold_4F3A60,
	Ammo:         C.nox_xxx_pickupAmmo_4F3B00,
	SpellBook:    C.nox_xxx_pickupSpellbook_4F3C60,
	AbilityBook:  C.nox_xxx_pickupAbilitybook_4F3CE0,
	Crown:        C.sub_4F3400,
	AudEvent:     C.nox_objectPickupAudEvent_4F3D50,
	AnkhTradable: C.nox_xxx_pickupAnkhTradable_4F3DD0,
}

//export sub_57B370
func sub_57B370(cl, sub, typ int32) byte {
	return ItemAllowedClassMask_57B370(object.Class(cl), object.SubClass(sub), int(typ))
}

//export sub_419E10
func sub_419E10(unit *nox_object_t, loading int32) {
	GetServer().S().Players.SetPlayerSaveLoading_419E10(asObjectS(unit), loading)
}

//export sub_419E60
func sub_419E60(unit *nox_object_t) int32 {
	return int32(bool2int(GetServer().S().Players.IsPlayerSaveLoading_419E60(asObjectS(unit))))
}

//export sub_419EA0
func sub_419EA0() int32 {
	return int32(bool2int(GetServer().S().Players.AnyPlayerSaveLoading_419EA0()))
}

//export nox_xxx_playerClassCanUseItem_57B3D0
func nox_xxx_playerClassCanUseItem_57B3D0(item *nox_object_t, cl int8) int32 {
	return int32(bool2int(PlayerClassCanUseItem_57B3D0(asObjectS(item), player.Class(cl))))
}
