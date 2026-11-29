package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

type mapgenDimension = C.int32_t

//export nox_xxx_mapGenRoundFloatToPtr_520DF0
func nox_xxx_mapGenRoundFloatToPtr_520DF0(pos *C.float2, destination *C.uint32_t) C.longlong {
	cell := unsafe.Slice(destination, 2)
	cell[0] = C.uint32_t(mapgenGridCoordinate(float32(pos.field_0)))
	y := mapgenGridCoordinate(float32(pos.field_4))
	cell[1] = C.uint32_t(y)
	return C.longlong(y)
}

//export nox_xxx_mapGenUpdateRoomRect_521850
func nox_xxx_mapGenUpdateRoomRect_521850(room *C.uint8_t) *C.uint8_t {
	updateMapgenRoomRect((*mapgenRoomGeometry)(unsafe.Pointer(room)))
	return room
}

//export nox_xxx_mapGenSetRoomPos_521880
func nox_xxx_mapGenSetRoomPos_521880(room *C.uint32_t, pos *C.float2) *C.uint32_t {
	setMapgenRoomPosition((*mapgenRoomGeometry)(unsafe.Pointer(room)), (*[2]float32)(unsafe.Pointer(pos)))
	return room
}

//export sub_521AA0
func sub_521AA0(room *C.uint32_t, direction C.int) C.int {
	switch *room {
	case 1:
		return 0
	case 2:
		return C.int(bool2int(direction == 1))
	case 3:
		return C.int(bool2int(direction == 0))
	case 4:
		return C.int(bool2int(direction == 3))
	case 5:
		return C.int(bool2int(direction == 2))
	default:
		// Compare the incoming 32-bit address at the room's native width.
		return C.int(bool2int(uintptr(uint32(direction)) == uintptr(unsafe.Pointer(room))))
	}
}
