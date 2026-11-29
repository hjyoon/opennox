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
	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_xfer_saveObj51DF90        func(cf *cryptfile.CryptFile, a1p *server.Object) int
	Nox_xxx_XFer_ReadShopItem_52A840  func(a1 unsafe.Pointer, a2 int)
	Nox_xxx_XFer_WriteShopItem_52A5F0 func(a1 unsafe.Pointer)
)

func init() {
	registerObjectXferWithContext("DefaultXfer", C.nox_xxx_XFerDefault_4F49A0, nox_xxx_XFerDefault_4F49A0)
	registerObjectXferWithContext("SpellPagePedestalXfer", C.nox_xxx_XFerSpellPagePedistal_4F4A20, nox_xxx_XFerSpellPagePedistal_4F4A20)
	registerObjectXfer("SpellRewardXfer", C.nox_xxx_XFerSpellReward_4F5F30, nox_xxx_XFerSpellReward_4F5F30)
	registerObjectXfer("AbilityRewardXfer", C.nox_xxx_XFerAbilityReward_4F6240, nox_xxx_XFerAbilityReward_4F6240)
	registerObjectXfer("FieldGuideXfer", C.nox_xxx_XFerFieldGuide_4F6390, nox_xxx_XFerFieldGuide_4F6390)
	registerObjectXferWithContext("ReadableXfer", C.nox_xxx_XFerReadable_4F4AB0, nox_xxx_XFerReadable_4F4AB0)
	registerObjectXferWithContext("ExitXfer", C.nox_xxx_XFerExit_4F4B90, nox_xxx_XFerExit_4F4B90)
	registerObjectXferWithContext("DoorXfer", C.nox_xxx_XFerDoor_4F4CB0, nox_xxx_XFerDoor_4F4CB0)
	registerObjectXferWithContext("TriggerXfer", C.nox_xxx_unitTriggerXfer_4F4E50, nox_xxx_unitTriggerXfer_4F4E50)
	registerObjectXfer("MonsterXfer", C.nox_xxx_XFerMonster_528DB0, nox_xxx_XFerMonster_528DB0)
	registerObjectXferWithContext("HoleXfer", C.nox_xxx_XFerHole_4F51D0, nox_xxx_XFerHole_4F51D0)
	registerObjectXferWithContext("TransporterXfer", C.nox_xxx_XFerTransporter_4F5300, nox_xxx_XFerTransporter_4F5300)
	registerObjectXferWithContext("ElevatorXfer", C.nox_xxx_XFerElevator_4F53D0, nox_xxx_XFerElevator_4F53D0)
	registerObjectXferWithContext("ElevatorShaftXfer", C.nox_xxx_XFerElevatorShaft_4F54A0, nox_xxx_XFerElevatorShaft_4F54A0)
	registerObjectXferWithContext("MoverXfer", C.nox_xxx_XFerMover_4F5730, nox_xxx_XFerMover_4F5730)
	registerObjectXferWithContext("GlyphXfer", C.nox_xxx_XFerGlyph_4F5890, nox_xxx_XFerGlyph_4F5890)
	registerObjectXfer("InvisibleLightXfer", C.nox_xxx_XFerInvLight_4F5AA0, nox_xxx_XFerInvLight_4F5AA0)
	registerObjectXfer("SentryXfer", C.nox_xxx_XFerSentry_4F5E50, nox_xxx_XFerSentry_4F5E50)
	registerObjectXfer("WeaponXfer", C.nox_xxx_XFerWeapon_4F64A0, nox_xxx_XFerWeapon_4F64A0)
	registerObjectXfer("ArmorXfer", C.nox_xxx_XFerArmor_4F6860, nox_xxx_XFerArmor_4F6860)
	registerObjectXfer("TeamXfer", C.nox_xxx_XFerTeam_4F6D20, nox_xxx_XFerTeam_4F6D20)
	registerObjectXfer("GoldXfer", C.nox_xxx_XFerGold_4F6EC0, nox_xxx_XFerGold_4F6EC0)
	registerObjectXfer("AmmoXfer", C.nox_xxx_XFerAmmo_4F6B20, nox_xxx_XFerAmmo_4F6B20)
	registerObjectXfer("NPCXfer", C.nox_xxx_XFerNPC_52ADE0, nox_xxx_XFerNPC_52ADE0)
	registerObjectXfer("ObeliskXfer", C.nox_xxx_XFerObelisk_4F6F60, nox_xxx_XFerObelisk_4F6F60)
	registerObjectXfer("ToxicCloudXfer", C.nox_xxx_XFerToxicCloud_4F70A0, nox_xxx_XFerToxicCloud_4F70A0)
	registerObjectXfer("MonsterGeneratorXfer", C.nox_xxx_XFerMonsterGen_4F7130, nox_xxx_XFerMonsterGen_4F7130)
	registerObjectXfer("RewardMarkerXfer", C.nox_xxx_XFerRewardMarker_4F74D0, nox_xxx_XFerRewardMarker_4F74D0)
}

func registerObjectXfer[T ~int32](name string, addr unsafe.Pointer, xfer func(*nox_object_t) T) {
	server.RegisterObjectXferGo(name, addr, func(obj *server.Object, _ unsafe.Pointer) int32 {
		return int32(xfer(asObjectC(obj)))
	})
}

func registerObjectXferWithContext[T ~int32](name string, addr unsafe.Pointer, xfer func(*nox_object_t, unsafe.Pointer) T) {
	server.RegisterObjectXferGo(name, addr, func(obj *server.Object, context unsafe.Pointer) int32 {
		return int32(xfer(asObjectC(obj), context))
	})
}

//export nox_xxx_xfer_saveObj_51DF90
func nox_xxx_xfer_saveObj_51DF90(a1 *nox_object_t) int32 {
	return int32(Nox_xxx_xfer_saveObj51DF90(cryptfile.Global(), asObjectS(a1)))
}

//export nox_xxx_XFer_ReadShopItem_52A840
func nox_xxx_XFer_ReadShopItem_52A840(a1 unsafe.Pointer, a2_cgo int32) {
	a2 := int(a2_cgo)
	Nox_xxx_XFer_ReadShopItem_52A840(a1, a2)
}

//export nox_xxx_XFer_WriteShopItem_52A5F0
func nox_xxx_XFer_WriteShopItem_52A5F0(a1 unsafe.Pointer) {
	Nox_xxx_XFer_WriteShopItem_52A5F0(a1)
}

func Get_nox_xxx_XFerFieldGuide_4F6390() unsafe.Pointer {
	return C.nox_xxx_XFerFieldGuide_4F6390
}

func Get_nox_xxx_XFerSpellReward_4F5F30() unsafe.Pointer {
	return C.nox_xxx_XFerSpellReward_4F5F30
}

func Get_nox_xxx_XFerWeapon_4F64A0() unsafe.Pointer {
	return C.nox_xxx_XFerWeapon_4F64A0
}

func Get_nox_xxx_XFerArmor_4F6860() unsafe.Pointer {
	return C.nox_xxx_XFerArmor_4F6860
}

func Get_nox_xxx_XFerAmmo_4F6B20() unsafe.Pointer {
	return C.nox_xxx_XFerAmmo_4F6B20
}

func Get_nox_xxx_XFerTeam_4F6D20() unsafe.Pointer {
	return C.nox_xxx_XFerTeam_4F6D20
}

func Get_nox_xxx_XFerGold_4F6EC0() unsafe.Pointer {
	return C.nox_xxx_XFerGold_4F6EC0
}

func Get_nox_xxx_XFerObelisk_4F6F60() unsafe.Pointer {
	return C.nox_xxx_XFerObelisk_4F6F60
}

func Get_nox_xxx_XFerToxicCloud_4F70A0() unsafe.Pointer {
	return C.nox_xxx_XFerToxicCloud_4F70A0
}

func Get_nox_xxx_XFerMonsterGen_4F7130() unsafe.Pointer {
	return C.nox_xxx_XFerMonsterGen_4F7130
}

func Get_nox_xxx_XFerRewardMarker_4F74D0() unsafe.Pointer {
	return C.nox_xxx_XFerRewardMarker_4F74D0
}

func Get_nox_xxx_XFerAbilityReward_4F6240() unsafe.Pointer {
	return C.nox_xxx_XFerAbilityReward_4F6240
}

func Get_nox_xxx_XFerDoor_4F4CB0() unsafe.Pointer {
	return C.nox_xxx_XFerDoor_4F4CB0
}

func Get_nox_xxx_UnitTriggerXfer_4F4E50() unsafe.Pointer {
	return C.nox_xxx_unitTriggerXfer_4F4E50
}

func Get_nox_xxx_XFerExit_4F4B90() unsafe.Pointer {
	return C.nox_xxx_XFerExit_4F4B90
}

func Get_nox_xxx_XFerHole_4F51D0() unsafe.Pointer {
	return C.nox_xxx_XFerHole_4F51D0
}

func Get_nox_xxx_XFerTransporter_4F5300() unsafe.Pointer {
	return C.nox_xxx_XFerTransporter_4F5300
}

func Get_nox_xxx_XFerElevator_4F53D0() unsafe.Pointer {
	return C.nox_xxx_XFerElevator_4F53D0
}

func Get_nox_xxx_XFerElevatorShaft_4F54A0() unsafe.Pointer {
	return C.nox_xxx_XFerElevatorShaft_4F54A0
}

func Get_nox_xxx_XFerMover_4F5730() unsafe.Pointer {
	return C.nox_xxx_XFerMover_4F5730
}

func Get_nox_xxx_XFerGlyph_4F5890() unsafe.Pointer {
	return C.nox_xxx_XFerGlyph_4F5890
}

func objectMapScriptHandlerNative4F4530(object *server.Object, context unsafe.Pointer) int32 {
	return scriptHandlerXferRuntime4F5580(&object.ScriptPickup, context)
}

func Nox_xxx_mapReadWriteObjData_4F4530(a1 *server.Object, a2 int) int {
	return int(objectMapReadWriteNative4F4530(cryptfile.Global(), a1, int32(a2)))
}
