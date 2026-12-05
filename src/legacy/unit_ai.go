package legacy

/*
#include "defs.h"
#include "GAME1_1.h"
#include "GAME2_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "noxstring_format_abi.h"
#include "server__script__script.h"
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

type cgoAIAction = monsterAIAction

var monsterActionABI = map[ai.ActionType]monsterActionNativeCallbacks{
	ai.ACTION_FACE_LOCATION: {update: C.sub_545210, cancel: C.nox_ai_action_pop_532100},
	ai.ACTION_FACE_OBJECT:   {update: C.sub_545300, cancel: C.nox_ai_action_pop_532100},
	ai.ACTION_FACE_ANGLE:    {update: C.sub_545340, cancel: C.nox_ai_action_pop_532100},
	ai.ACTION_SET_ANGLE:     {update: C.sub_5453E0, cancel: C.nox_ai_action_pop_532100},
	ai.ACTION_DYING: {
		start:  C.nox_xxx_mobGenericDeath_544C40,
		update: C.sub_544D60,
		end:    C.nox_xxx_zombieBurnDeleteCheck_544CA0,
	},
	ai.ACTION_DEAD: {start: C.nox_xxx_mobActionDead1_544D80, update: C.nox_xxx_mobActionDead2_544EC0},
}

func monsterActionNativeSlots(action ai.ActionType) monsterActionNativeCallbacks {
	return monsterActionABI[action]
}

func invokeMonsterActionNative(callback unsafe.Pointer, unit *server.Object) {
	ccall.CallVoidPtr(callback, unit.CObj())
}

//export nox_ai_debug_vprintf_5341A0
func nox_ai_debug_vprintf_5341A0(format *C.nox_format_byte, args *C.nox_format_args) {
	if !noxflags.HasEngine(noxflags.EngineShowAI) {
		return
	}
	text := memmap.PtrUint8(0x5D4594, 2487996)
	legacyFormat(text, math.MaxInt32, (*byte)(unsafe.Pointer(format)), args)
	if noxflags.HasEngine(noxflags.EngineShowAI) {
		ai.Log.Printf("%s", GoString((*C.char)(unsafe.Pointer(text))))
	}
}

//export sub_545E60
func sub_545E60(monster *nox_object_t) int32 {
	return int32(asObjectS(monster).ReactToRecentDamage_545E60())
}

//export nox_xxx_gameSetAudioFadeoutMb_501AC0
func nox_xxx_gameSetAudioFadeoutMb_501AC0(v_cgo int32) {
	v := int(v_cgo)
	Nox_xxx_gameSetAudioFadeoutMb_501AC0(v)
}

//export nox_xxx_monsterPopAction_50A160
func nox_xxx_monsterPopAction_50A160(monster *nox_object_t) int32 {
	return int32(asObjectS(monster).MonsterPopAction())
}

//export nox_xxx_monsterPushAction_50A260_impl
func nox_xxx_monsterPushAction_50A260_impl(u *nox_object_t, act_cgo int32, file *C.char, line_cgo int32) unsafe.Pointer {
	act := int(act_cgo)
	line := int(line_cgo)
	return asObjectS(u).MonsterPushActionImpl(ai.ActionType(act), GoString(file), line).C()
}

//export nox_xxx_unitUpdateMonster_50A5C0
func nox_xxx_unitUpdateMonster_50A5C0(monster *nox_object_t) {
	Nox_xxx_unitUpdateMonster_50A5C0(asObjectS(monster))
}

//export nox_xxx_unitUpdateSightMB_5281F0
func nox_xxx_unitUpdateSightMB_5281F0(monster *nox_object_t) {
	UpdateMonsterSight_5281F0(asObjectS(monster))
}

//export nox_xxx_aiLostSight_528560
func nox_xxx_aiLostSight_528560(monster *nox_object_t, index C.int) C.int {
	return C.int(bool2int(removeMonsterSightTarget_528560(asObjectS(monster), int(index))))
}

//export sub_528610
func sub_528610(monster *nox_object_t) {
	if unit := asObjectS(monster); unit != nil && unit.Class().Has(object.ClassMonster) {
		GetServer().S().MonsterSelectEnemy528610(unit)
	}
}

//export nox_xxx_monsterUpdateSeenEnemies_5286D0
func nox_xxx_monsterUpdateSeenEnemies_5286D0(candidate, monster *nox_object_t) {
	considerMonsterSightCandidate_5286D0(asObjectS(candidate), asObjectS(monster))
}

//export nox_xxx_monsterVisionSeeEnemy_5287B0
func nox_xxx_monsterVisionSeeEnemy_5287B0(monster, target *nox_object_t) {
	addMonsterSightTarget_5287B0(asObjectS(monster), asObjectS(target))
}

//export sub_528910
func sub_528910(monster, target *nox_object_t) C.int {
	return C.int(bool2int(forgetMonsterSightTarget_528910(asObjectS(monster), asObjectS(target))))
}

//export sub_528990
func sub_528990(target *nox_object_t) C.int {
	ForgetTargetForMonsters_528990(asObjectS(target))
	return 0
}

//export sub_528950
func sub_528950(monster, target *nox_object_t) C.int {
	obj := asObjectS(monster)
	if obj == nil || target == nil || !obj.Class().Has(object.ClassMonster) {
		return 0
	}
	return C.int(bool2int(obj.UpdateDataMonster().HasSightTarget_528950(asObjectS(target))))
}

//export nox_xxx_monsterClearActionStack_50A3A0
func nox_xxx_monsterClearActionStack_50A3A0(monster *nox_object_t) {
	asObjectS(monster).ClearActionStack()
}

//export nox_xxx_checkMobAction_50A0D0
func nox_xxx_checkMobAction_50A0D0(monster *nox_object_t, actionCode int32) int32 {
	action := int(actionCode)
	return int32(bool2int(asObjectS(monster).UpdateDataMonster().HasAction(ai.ActionType(action))))
}

//export nox_xxx_generateRetreatPath_50CA00
func nox_xxx_generateRetreatPath_50CA00(ptr unsafe.Pointer, sz_cgo int32, obj *nox_object_t, p *C.float2) int32 {
	sz := int(sz_cgo)
	return int32(GetServer().BuildRetreatPath_50CA00(unsafe.Slice((*types.Pointf)(ptr), sz), asObjectS(obj), (*types.Pointf)(unsafe.Pointer(p))))
}

//export nox_xxx_creatureSetDetailedPath_50D220
func nox_xxx_creatureSetDetailedPath_50D220(obj *nox_object_t, p *C.float2) {
	GetServer().SetDetailedCreaturePath_50D220(asObjectS(obj), (*types.Pointf)(unsafe.Pointer(p)))
}

//export sub_50B810
func sub_50B810(obj *nox_object_t, p *C.float2) int32 {
	return int32(bool2int(GetServer().PathPositionWalkable_50B810(asObjectS(obj), (*types.Pointf)(unsafe.Pointer(p)))))
}

//export sub_50CB20
func sub_50CB20(obj *nox_object_t, p *C.float2) *nox_waypoint_t {
	return asWaypointC(GetServer().FindReachableWaypoint_50CB20(asObjectS(obj), (*types.Pointf)(unsafe.Pointer(p))))
}

//export sub_50B500
func sub_50B500() {
	GetServer().S().AI.Paths.ClearPathCalculated_50B500()
}

//export sub_50B510
func sub_50B510() {
	GetServer().S().AI.Paths.ResetPathCalculation_50B510()
}

//export sub_50CB00
func sub_50CB00() int32 {
	points := GetServer().S().AI.Paths.WorkingPathPoints_50CB10()
	return int32(len(points))
}

//export sub_50CB10
func sub_50CB10() unsafe.Pointer {
	points := GetServer().S().AI.Paths.WorkingPathPoints_50CB10()
	if len(points) == 0 {
		return nil
	}
	return unsafe.Pointer(&points[0])
}

func Nox_xxx_mobSearchEdible_544A00(monster *server.Object, radius float32) *server.Object {
	return asObjectS(C.nox_xxx_mobSearchEdible_544A00(asObjectC(monster), C.float(radius)))
}
func Nox_xxx_weaponGetStaminaByType_4F7E80(weaponFlags int) int {
	return int(server.WeaponStaminaByType4F7E80(uint32(weaponFlags)))
}
