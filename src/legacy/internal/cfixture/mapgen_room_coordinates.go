package cfixture

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

func RoundMapgenGridPoint(position, grid unsafe.Pointer) int64 {
	return int64(C.nox_xxx_mapGenRoundFloatToPtr_520DF0((*C.float2)(position), (*C.uint32_t)(grid)))
}

func SetMapgenRoomPosition(room, position unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_mapGenSetRoomPos_521880((*C.uint32_t)(room), (*C.float2)(position)))
}

func UpdateMapgenRoomBounds(room unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_mapGenUpdateRoomRect_521850((*C.uint8_t)(room)))
}
