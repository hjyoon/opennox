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
func nox_xxx_mapGenRoundFloatToPtr_520DF0(position *C.float2, destination *C.uint32_t) C.longlong {
	grid := (*[2]legacyUint32)(unsafe.Pointer(destination))
	return C.longlong(roundMapgenGridPoint_520DF0(asMapgenWaypointPoint(position), grid))
}

//export nox_xxx_mapGenUpdateRoomRect_521850
func nox_xxx_mapGenUpdateRoomRect_521850(room *C.uint8_t) *C.uint8_t {
	geometry := updateMapgenRoomBounds_521850((*mapgenRoomGeometry)(unsafe.Pointer(room)))
	return (*C.uint8_t)(unsafe.Pointer(geometry))
}

//export nox_xxx_mapGenSetRoomPos_521880
func nox_xxx_mapGenSetRoomPos_521880(room *C.uint32_t, position *C.float2) *C.uint32_t {
	geometry := setMapgenRoomPosition_521880((*mapgenRoomGeometry)(unsafe.Pointer(room)), asMapgenWaypointPoint(position))
	return (*C.uint32_t)(unsafe.Pointer(geometry))
}

//export sub_521AA0
func sub_521AA0(room *C.uint32_t, direction C.int) C.int {
	return C.int(bool2int(mapgenRoomSideBlocked_521AA0(room, direction)))
}
