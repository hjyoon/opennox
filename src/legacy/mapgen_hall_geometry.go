package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_mapgenConnectionPointNearNative_523C30
func nox_mapgenConnectionPointNearNative_523C30(room *C.uint8_t, point *C.float2) C.int {
	return mapgenHallPointOnEdge(room, asMapgenWaypointPoint(point), false)
}

//export sub_523C30
func sub_523C30(room, point C.int) C.int {
	raw := mapgenResolveListedRoom(uint32(room))
	output := resolveMapgenPointer(uintptr(uint32(point)))
	return nox_mapgenConnectionPointNearNative_523C30((*C.uint8_t)(unsafe.Pointer(raw)), (*C.float2)(output))
}

//export nox_mapgenConnectionPointFarNative_523CB0
func nox_mapgenConnectionPointFarNative_523CB0(room *C.uint8_t, point *C.float2) C.int {
	return mapgenHallPointOnEdge(room, asMapgenWaypointPoint(point), true)
}

//export sub_523CB0
func sub_523CB0(room, point C.int) C.int {
	raw := mapgenResolveListedRoom(uint32(room))
	output := resolveMapgenPointer(uintptr(uint32(point)))
	return nox_mapgenConnectionPointFarNative_523CB0((*C.uint8_t)(unsafe.Pointer(raw)), (*C.float2)(output))
}

//export nox_mapgenConnectionPointCenterNative_523D30
func nox_mapgenConnectionPointCenterNative_523D30(room *C.uint8_t, point *C.float2) *C.float {
	if room != nil && point != nil {
		mapgenHallPointCenter((*mapgenRoomGeometry)(unsafe.Pointer(room)), asMapgenWaypointPoint(point))
	}
	return (*C.float)(unsafe.Pointer(room))
}

//export sub_523D30
func sub_523D30(room, point *C.float) *C.float {
	raw := resolveMapgenPointer(uintptr(unsafe.Pointer(room)))
	output := resolveMapgenPointer(uintptr(unsafe.Pointer(point)))
	return nox_mapgenConnectionPointCenterNative_523D30((*C.uint8_t)(raw), (*C.float2)(output))
}

//export nox_mapgenAdjustHallNative_523A10
func nox_mapgenAdjustHallNative_523A10(room *C.uint8_t, target *C.nox_mapgen_readonly_float_t) C.int {
	accepted := mapgenAdjustHall((*mapgenRoomGeometry)(unsafe.Pointer(room)), (*mapgenRoomGeometry)(unsafe.Pointer(target)))
	return C.int(bool2int(accepted))
}

//export sub_523A10
func sub_523A10(room C.int, target *C.float) C.int {
	raw := mapgenResolveListedRoom(uint32(room))
	return nox_mapgenAdjustHallNative_523A10((*C.uint8_t)(unsafe.Pointer(raw)), (*C.nox_mapgen_readonly_float_t)(unsafe.Pointer(target)))
}
