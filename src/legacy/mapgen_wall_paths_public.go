package legacy

/*
#include "GAME3_2.h"
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export sub_526C40
func sub_526C40(mode C.int) C.int { return C.int(setMapgenWallMode_526C40(int32(mode))) }

//export sub_526C80
func sub_526C80(mode C.int) C.int {
	return setMapgenWallMergeMode_526C80(mode, nil)
}

//export sub_526D50
func sub_526D50(direction C.int) C.int {
	return selectMapgenWallDirection_526D50(direction, nil)
}

//export sub_524500
func sub_524500(pos *C.float2, count C.int) C.int {
	return placeMapgenHorizontalWallStrip_524500(asMapgenWaypointPoint(pos), count, nil)
}

//export sub_524550
func sub_524550(pos *C.int, count C.int) C.int {
	return placeMapgenVerticalWallStrip_524550((*mapgenWaypointPoint)(unsafe.Pointer(pos)), count, nil)
}

//export sub_525330
func sub_525330(pos *C.float2, count C.int) {
	removeMapgenHorizontalWallStrip_525330(asMapgenWaypointPoint(pos), count, nil)
}

//export sub_525370
func sub_525370(pos *C.float2, count C.int) {
	removeMapgenVerticalWallStrip_525370(asMapgenWaypointPoint(pos), count, nil)
}

//export sub_526DD0
func sub_526DD0(pos *C.float2, out *unsafe.Pointer) C.int {
	return lookupMapgenWall_526DD0(asMapgenWaypointPoint(pos), out, nil)
}

//export sub_527030
func sub_527030(pos *C.float2) C.int {
	return removeMapgenWall_527030(asMapgenWaypointPoint(pos), nil)
}
