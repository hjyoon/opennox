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

func Nox_xxx_unitHunt_5157A0(a1 *server.Object) {
	C.nox_xxx_unitHunt_5157A0(asObjectC(a1))
}
