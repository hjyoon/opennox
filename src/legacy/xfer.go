package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_2.h"
#include "server__script__script.h"
#include "xfer_door_4f4cb0.h"
#include "xfer_trigger_4f4e50.h"
#include "xfer_hole_4f51d0.h"
#include "xfer_transporter_4f5300.h"
#include "xfer_elevator_4f53d0.h"
#include "xfer_elevator_shaft_4f54a0.h"
#include "xfer_mover_4f5730.h"
#include "xfer_glyph_4f5890.h"
#include "xfer_invlight_4f5aa0.h"
#include "xfer_sentry_4f5e50.h"
#include "xfer_spell_reward_4f5f30.h"
#include "xfer_ability_reward_4f6240.h"
#include "xfer_field_guide_4f6390.h"
#include "xfer_weapon_4f64a0.h"
#include "xfer_armor_4f6860.h"
#include "xfer_ammo_4f6b20.h"
#include "xfer_team_4f6d20.h"
#include "xfer_gold_4f6ec0.h"
#include "xfer_obelisk_4f6f60.h"
#include "xfer_toxic_cloud_4f70a0.h"
#include "xfer_monster_generator_4f7130.h"
#include "xfer_reward_marker_4f74d0.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
)

var objectXferIDs = objectXferIdentities{
	Default:           C.nox_xxx_XFerDefault_4F49A0,
	SpellPagePedestal: C.nox_xxx_XFerSpellPagePedistal_4F4A20,
	SpellReward:       C.nox_xxx_XFerSpellReward_4F5F30,
	AbilityReward:     C.nox_xxx_XFerAbilityReward_4F6240,
	FieldGuide:        C.nox_xxx_XFerFieldGuide_4F6390,
	Readable:          C.nox_xxx_XFerReadable_4F4AB0,
	Exit:              C.nox_xxx_XFerExit_4F4B90,
	Door:              C.nox_xxx_XFerDoor_4F4CB0,
	Trigger:           C.nox_xxx_unitTriggerXfer_4F4E50,
	Monster:           C.nox_xxx_XFerMonster_528DB0,
	Hole:              C.nox_xxx_XFerHole_4F51D0,
	Transporter:       C.nox_xxx_XFerTransporter_4F5300,
	Elevator:          C.nox_xxx_XFerElevator_4F53D0,
	ElevatorShaft:     C.nox_xxx_XFerElevatorShaft_4F54A0,
	Mover:             C.nox_xxx_XFerMover_4F5730,
	Glyph:             C.nox_xxx_XFerGlyph_4F5890,
	InvisibleLight:    C.nox_xxx_XFerInvLight_4F5AA0,
	Sentry:            C.nox_xxx_XFerSentry_4F5E50,
	Weapon:            C.nox_xxx_XFerWeapon_4F64A0,
	Armor:             C.nox_xxx_XFerArmor_4F6860,
	Team:              C.nox_xxx_XFerTeam_4F6D20,
	Gold:              C.nox_xxx_XFerGold_4F6EC0,
	Ammo:              C.nox_xxx_XFerAmmo_4F6B20,
	NPC:               C.nox_xxx_XFerNPC_52ADE0,
	Obelisk:           C.nox_xxx_XFerObelisk_4F6F60,
	ToxicCloud:        C.nox_xxx_XFerToxicCloud_4F70A0,
	MonsterGenerator:  C.nox_xxx_XFerMonsterGen_4F7130,
	RewardMarker:      C.nox_xxx_XFerRewardMarker_4F74D0,
}

//export nox_xxx_xfer_saveObj_51DF90
func nox_xxx_xfer_saveObj_51DF90(obj *nox_object_t) int32 {
	return int32(SaveMapObjectAndInventory_51DF90(cryptfile.Global(), asObjectS(obj)))
}

//export nox_xxx_XFer_ReadShopItem_52A840
func nox_xxx_XFer_ReadShopItem_52A840(itemRecord unsafe.Pointer, recordVersion int32) {
	Nox_xxx_XFer_ReadShopItem_52A840(itemRecord, int(recordVersion))
}

//export nox_xxx_XFer_WriteShopItem_52A5F0
func nox_xxx_XFer_WriteShopItem_52A5F0(itemRecord unsafe.Pointer) {
	Nox_xxx_XFer_WriteShopItem_52A5F0(itemRecord)
}
