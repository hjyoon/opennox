package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

type mapgenDimension = C.int32_t

func asMapgenWaypointPoint(point *C.float2) *mapgenWaypointPoint {
	return (*mapgenWaypointPoint)(unsafe.Pointer(point))
}

var (
	_ = [1]struct{}{}[unsafe.Sizeof(C.float2{})-unsafe.Sizeof(mapgenWaypointPoint{})]
	_ = [1]struct{}{}[unsafe.Offsetof(C.float2{}.field_4)-unsafe.Offsetof(mapgenWaypointPoint{}.y)]
)

//export nox_xxx_mapGenRoundFloatToPtr_520DF0
func nox_xxx_mapGenRoundFloatToPtr_520DF0(pos *C.float2, destination *C.uint32_t) C.longlong {
	cell := unsafe.Slice(destination, 2)
	point := asMapgenWaypointPoint(pos)
	cell[0] = C.uint32_t(mapgenGridCoordinate(float32(point.x)))
	y := mapgenGridCoordinate(float32(point.y))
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
	return C.int(bool2int(mapgenRoomSideBlocked(room, direction)))
}
