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
)

//export nox_xxx_unitIsUnitTT_4E7C80
func nox_xxx_unitIsUnitTT_4E7C80(owner *nox_object_t, typeIndex int32) int32 {
	return CountOwnedObjectsOfType_4E7C80(asObjectS(owner), typeIndex)
}

//export nox_xxx_inventoryCountObjects_4E7D30
func nox_xxx_inventoryCountObjects_4E7D30(owner *nox_object_t, typeInd int32) int32 {
	return Nox_xxx_inventoryCountObjects_4E7D30(asObjectS(owner), typeInd)
}

//export nox_xxx_unitMove_4E7010
func nox_xxx_unitMove_4E7010(unit *nox_object_t, destination *C.float2) {
	unitMovePoint4E7010(asObjectS(unit), (*types.Pointf)(unsafe.Pointer(destination)))
}

//export nox_xxx_teleportToMB_4E7190
func nox_xxx_teleportToMB_4E7190(unit *nox_object_t, destination *C.float2) {
	TeleportToMBPoint4E7190(asObjectS(unit), (*types.Pointf)(unsafe.Pointer(destination)))
}
