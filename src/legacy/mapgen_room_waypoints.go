package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_mapgenAddRoomPointNative_522CA0
func nox_mapgenAddRoomPointNative_522CA0(raw *C.uint8_t, source *C.nox_mapgen_readonly_point_t) C.char {
	room := (*mapgenRoomRecord)(unsafe.Pointer(raw))
	return C.char(addMapgenRoomPoint_522CA0(room, (*mapgenWaypointPoint)(unsafe.Pointer(source))))
}

//export sub_522CA0
func sub_522CA0(room C.int, point *C.float) C.char {
	return nox_mapgenAddRoomPointNative_522CA0(mapgenThemeByToken(room),
		(*C.nox_mapgen_readonly_point_t)(unsafe.Pointer(point)))
}

//export nox_mapgenConnectRoomLinesNative_522D30
func nox_mapgenConnectRoomLinesNative_522D30(theme *C.uint8_t) *C.float {
	legacyMapgenLayout.connectRoomLines_522D30((*mapgenThemeAlgorithm)(unsafe.Pointer(theme)), nil)
	return nil
}

//export sub_522D30
func sub_522D30(theme C.int) *C.float {
	return nox_mapgenConnectRoomLinesNative_522D30(mapgenThemeByToken(theme))
}

//export nox_mapgenConnectRoomPointsNative_522F40
func nox_mapgenConnectRoomPointsNative_522F40(theme *C.uint8_t) *C.uint8_t {
	algorithm := (*mapgenThemeAlgorithm)(unsafe.Pointer(theme))
	return (*C.uint8_t)(unsafe.Pointer(legacyMapgenLayout.connectRoomPoints_522F40(algorithm, nil)))
}

//export nox_xxx_mapGenTryNextRoom_522F40
func nox_xxx_mapGenTryNextRoom_522F40(theme *C.uint32_t) *C.uint8_t {
	raw := (*C.uint8_t)(resolveMapgenPointer(uintptr(unsafe.Pointer(theme))))
	return nox_mapgenConnectRoomPointsNative_522F40(raw)
}
