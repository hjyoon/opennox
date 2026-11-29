package legacy

/*
#include "common/alloc/classes/alloc_class.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "xfer_invlight_4f5aa0.h"

int nox_xxx_damageDefaultProc_4E0B30_go(nox_object_t* target, nox_object_t* source,
	nox_object_t* weapon, int damage, int damage_type);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func init() {
	server.DefaultDamage = C.nox_xxx_damageDefaultProc_4E0B30_go
	server.DefaultDamageSound = C.nox_xxx_soundDefaultDamageSound_532E20
	server.DefaultXfer = C.nox_xxx_XFerDefault_4F49A0
}

var objectCreationIDs = objectCreationIdentities{
	createMonster:          C.nox_xxx_monsterCreateFn_54C480,
	createArmor:            C.sub_54C950,
	createWeapon:           C.nox_xxx_createWeapon_54C710,
	createObelisk:          C.nox_xxx_createFnObelisk_54CA10,
	createAnim:             C.nox_xxx_createFnAnim_54CA50,
	createTrigger:          C.nox_xxx_createTrigger_54CA60,
	createMonsterGenerator: C.nox_xxx_createMonsterGen_54CA90,
	createRewardMarker:     C.nox_xxx_createRewardMarker_54CAC0,
	initMonster:            C.nox_xxx_unitMonsterInit_4F0040,
	initPlayer:             C.nox_xxx_unitInitPlayer_4EFE80,
	initProjectile:         C.nox_xxx_unitProjectileInit_4F0380,
	initGrunt:              C.nox_xxx_unitGruntInit_4F0360,
	initSkeleton:           C.nox_xxx_unitSkeletonInit_4F0370,
	initSpark:              C.nox_xxx_unitSparkInit_4F0390,
	initFrog:               C.nox_xxx_initFrog_4F03B0,
	initChest:              C.nox_xxx_initChest_4F0400,
	initBoulder:            C.nox_xxx_unitBoulderInit_4F0420,
	initTower:              C.nox_xxx_unitTowerInit_4F0440,
	initBreak:              C.nox_xxx_breakInit_4F0570,
	initMonsterGenerator:   C.nox_xxx_unitInitGenerator_4F0590,
	initSkull:              C.nox_xxx_unitSkullInit_4F0450,
	initDirection:          C.sub_4F0490,
	initGold:               C.nox_xxx_unitInitGold_4F04B0,
}

//export nox_xxx_unitDefGetCount_4E3AC0
func nox_xxx_unitDefGetCount_4E3AC0() int32 { return int32(GetServer().S().Types.Count()) }

//export nox_xxx_newObjectWithTypeInd_4E3450
func nox_xxx_newObjectWithTypeInd_4E3450(ind_cgo int32) *nox_object_t {
	ind := int(ind_cgo)
	s := GetServer().S()
	return asObjectC(s.NewObjectByTypeInd(ind))
}

//export nox_xxx_objectTypeByIndHealthData
func nox_xxx_objectTypeByIndHealthData(ind_cgo int32) unsafe.Pointer {
	ind := int(ind_cgo)
	t := GetServer().S().Types.ByInd(ind)
	if t == nil {
		return nil
	}
	return t.Health().C()
}

//export nox_xxx_objectGetInitDataSize_4E4C50
func nox_xxx_objectGetInitDataSize_4E4C50(cobj *nox_object_t) C.uint32_t {
	return C.uint32_t(objectInitDataSize(asObjectS(cobj)))
}

//export sub_4F40A0
func sub_4F40A0(a1 *nox_object_t) C.int8_t {
	return C.int8_t(GetServer().S().Sub_4F40A0(asObjectS(a1)))
}

//export nox_xxx_objectHasSyncData_4E4C90
func nox_xxx_objectHasSyncData_4E4C90(cobj *nox_object_t, key C.uint) C.int {
	if objectHasSyncData(asObjectS(cobj), uint32(key)) {
		return 1
	}
	return 0
}

//export nox_xxx_getUnitDefDd10_4E3BA0
func nox_xxx_getUnitDefDd10_4E3BA0(ind_cgo int32) int32 {
	ind := int(ind_cgo)
	return int32(bool2int(GetServer().S().Types.ByInd(ind).Allowed()))
}

//export nox_xxx_getUnitName_4E39D0
func nox_xxx_getUnitName_4E39D0(cobj *nox_object_t) *C.char {
	return internCStr(GetServer().S().Types.ByInd(int(asObjectS(cobj).TypeInd)).ID())
}

//export sub_4E3B80
func sub_4E3B80(ind_cgo int32) int32 { ind := int(ind_cgo); return int32(bool2int(Sub_4E3B80(ind))) }

//export nox_xxx_getUnitNameByThingType_4E3A80
func nox_xxx_getUnitNameByThingType_4E3A80(ind_cgo int32) *C.char {
	ind := int(ind_cgo)
	if ind == 0 {
		return nil
	}
	return internCStr(GetServer().S().Types.ByInd(ind).ID())
}

//export nox_objectTypeGetXfer
func nox_objectTypeGetXfer(cstr *C.char) unsafe.Pointer {
	t := GetServer().S().Types.ByID(GoString(cstr))
	if t == nil {
		return nil
	}
	return t.Xfer
}

//export nox_objectTypeGetWorth
func nox_objectTypeGetWorth(cstr *C.char) int32 {
	t := GetServer().S().Types.ByID(GoString(cstr))
	if t == nil {
		return int32(-1)
	}
	return int32(t.Worth)
}

//export nox_xxx_newObjectByTypeID_4E3810
func nox_xxx_newObjectByTypeID_4E3810(cstr *C.char) *nox_object_t {
	obj := GetServer().S().NewObjectByTypeID(GoString(cstr))
	if obj == nil {
		return nil
	}
	return asObjectC(obj)
}

//export nox_xxx_getNameId_4E3AA0
func nox_xxx_getNameId_4E3AA0(cstr *C.char) int32 {
	return int32(GetServer().S().Types.IndByID(GoString(cstr)))
}

//export sub_415A30
func sub_415A30(a1 *C.char) int32 {
	t := GetServer().S().Sub415A30(GoString(a1))
	if t == nil {
		return int32(-1)
	}
	return int32(t.Ind())
}

//export sub_415EC0
func sub_415EC0(a1 *C.char) int32 {
	t := GetServer().S().Sub415EC0(GoString(a1))
	if t == nil {
		return int32(-1)
	}
	return int32(t.Ind())
}

func Get_nox_xxx_XFerInvLight_4F5AA0() unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_XFerInvLight_4F5AA0)
}
func Nox_call_objectType_new_go(a1 unsafe.Pointer, a2 *server.Object) {
	callObjectTypeConstructor(a1, asObjectC(a2))
}
