package legacy

/*
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "server__script__builtin.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_unitIsUnitTT_4E7C80
func nox_xxx_unitIsUnitTT_4E7C80(a1 *nox_object_t, a2 int32) int32 {
	return Nox_xxx_unitIsUnitTT_4E7C80(asObjectS(a1), a2)
}

//export nox_xxx_inventoryCountObjects_4E7D30
func nox_xxx_inventoryCountObjects_4E7D30(owner *nox_object_t, typeInd int32) int32 {
	return Nox_xxx_inventoryCountObjects_4E7D30(asObjectS(owner), typeInd)
}

//export nox_xxx_unitMove_4E7010
func nox_xxx_unitMove_4E7010(a1 *nox_object_t, pos *C.float2) {
	unitMovePoint4E7010(asObjectS(a1), (*types.Pointf)(unsafe.Pointer(pos)))
}

//export nox_xxx_teleportToMB_4E7190
func nox_xxx_teleportToMB_4E7190(a1 *nox_object_t, pos *C.float2) {
	TeleportToMBPoint4E7190(asObjectS(a1), (*types.Pointf)(unsafe.Pointer(pos)))
}
func Nox_xxx_unitSetHP_4E4560(obj *server.Object, amount uint16) {
	unitSetHPNative4E4560(obj, amount)
}
func Nox_xxx_mobInformOwnerHP_4EE4C0(a1 *server.Object) {
	mobInformOwnerHPCall4EE4C0(a1)
}
func Nox_xxx_protectMana_56F9E0(a1 int, a2 int16) {
	addPlayerProtectedStat(uint32(a1), uint32(a2))
}
func Nox_xxx_monsterWalkTo_514110(a1 *server.Object, a2 float32, a3 float32) {
	monsterWalkToCall514110(a1, a2, a3)
}
func Nox_xxx_monsterLookAt_5125A0(a1 *server.Object, a2 int) {
	monsterLookAtCall5125A0(a1, int32(a2))
}
func Nox_xxx_unitFreeze_4E79C0(a1 *server.Object, a2 int) {
	unitFreezeRuntime4E79C0(a1, uint32(a2))
}
func Nox_xxx_unitUnFreeze_4E7A60(a1 *server.Object, a2 int) {
	unitUnfreezeRuntime4E7A60(a1, uint32(a2))
}
func Nox_xxx_scriptMonsterRoam_512930(a1 *server.Object) {
	monsterWanderCall512930(a1)
}
func Nox_server_gotoHome(a1 *server.Object) {
	GetServer().S().ScriptMonsterGoHome512A00(a1)
}
func Nox_xxx_unitIdle_515820(a1 *server.Object) {
	unitIdleCall515820(a1)
}
func Nox_xxx_unitSetFollow_5158C0(a1 *server.Object, a2 *server.Object) {
	unitFollowCall5158C0(a1, a2)
}
func Nox_xxx_unitHunt_5157A0(a1 *server.Object) {
	C.nox_xxx_unitHunt_5157A0(asObjectC(a1))
}
func Nox_xxx_playerSubGold_4FA5D0(a1 *server.Object, a2 int) {
	game4GoldSub(a1, uint32(a2))
}
func Nox_xxx_playerAddGold_4FA590(a1 *server.Object, a2 int) {
	game4GoldAdd(a1, uint32(a2))
}
