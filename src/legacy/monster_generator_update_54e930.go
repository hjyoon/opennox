package legacy

/*
#include "defs.h"
#include "GAME1_1.h"
#include "GAME3_3.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
*/
import "C"

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func npcArmorValueNative415C00(item *server.Object) float32 {
	if item == nil || uint32(item.ObjClass)&0x2000000 == 0 {
		return 0
	}
	definition := GetServer().S().Modif.Nox_xxx_equipClothFindDefByTT413270(int(item.TypeInd))
	if definition == nil {
		return 0
	}
	value := definition.DamageCoeffOrArmor64
	if item.InitData == nil {
		return value
	}
	effect := item.InitDataModifier().Modifiers[0]
	if effect != nil && effect.Defend76.Fnc != nil {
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
			GetServer().S().Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(weapon)&0x7FFE40C != 0 {
			npcWeaponDequipNative53A030(owner, weapon)
		}
		weapon = next
	}
}

func monsterGeneratorRuntime54E930() server.MonsterGeneratorRuntime54E930 {
	outer := GetServer()
	return server.MonsterGeneratorRuntime54E930{
		QuestStage: func() uint32 {
			return uint32(Nox_game_getQuestStage_4E3CC0())
		},
		QuestGroup:           Nox_xxx_getQuestStage_51A930,
		MapTileAllowTeleport: mapTileAllowTeleport411A90,
		CreateAt: func(object, owner *server.Object, position types.Pointf) {
			outer.CreateObjectAt(object, owner, position)
		},
		ScriptCallback: func(
			callback *server.ScriptCallback,
			caller, trigger *server.Object,
			event server.ScriptEventType,
		) {
			outer.NoxScriptC().ScriptCallback(callback, caller, trigger, event)
		},
		SendSpawnFX: func(values [4]int32, length int16) {
			server.SendGeneratorSpawnFXNative523830(values, uint16(length), pointFXRuntimeForCall522FF0())
		},
		InventoryPut: func(owner, item *server.Object, report int32) {
			inventoryPutImpl4F3070(owner, item, report != 0)
		},
		EquipWeapon:       npcWeaponEquipNative53A2C0,
		EquipArmor:        npcArmorEquipNative53E520,
		QuestHealthFactor: func() float64 { return questParameterFloat(questHealthScale) },
		FloatToInt:        server.X87TruncateSignedDWORD419A70,
	}
}

var monsterGeneratorUpdateCall54E930 = func(object *server.Object) {
	GetServer().S().MonsterGeneratorUpdate54E930(object, monsterGeneratorRuntime54E930())
}
