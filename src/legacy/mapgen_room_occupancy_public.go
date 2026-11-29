package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export sub_520E60
func sub_520E60(pos *C.int2) unsafe.Pointer {
	grid := mapgenCurrentGrid()
	return unsafe.Pointer(grid.at(int32(pos.field_0), int32(pos.field_4)))
}

//export nox_mapgenRoomOccupyNative_521100
func nox_mapgenRoomOccupyNative_521100(raw *C.uint8_t) C.int {
	token := registerMapgenPointer(unsafe.Pointer(raw))
	if token == 0 {
		return 0
	}
	room := (*mapgenRoomGeometry)(unsafe.Pointer(raw))
	return C.int(mapgenSetRoomCells(room, token, mapgenCurrentGrid().at))
}

//export nox_mapgenRoomVacateNative_521180
func nox_mapgenRoomVacateNative_521180(raw *C.uint8_t) C.int {
	room := (*mapgenRoomGeometry)(unsafe.Pointer(raw))
	return C.int(mapgenSetRoomCells(room, 0, mapgenCurrentGrid().at))
}

//export nox_mapgenRoomAtNative_521200
func nox_mapgenRoomAtNative_521200(raw *C.uint8_t) unsafe.Pointer {
	room := (*mapgenRoomGeometry)(unsafe.Pointer(raw))
	token := mapgenFindRoomOccupant(room, mapgenCurrentGrid().at)
	if token == 0 {
		return nil
	}
	return resolveMapgenPointer(uintptr(token))
}

//export nox_mapgenRoomWithinThemeNative_5217A0
func nox_mapgenRoomWithinThemeNative_5217A0(rawTheme, rawRoom *C.uint8_t) C.int {
	theme := (*mapgenThemeBounds)(unsafe.Pointer(rawTheme))
	room := (*mapgenRoomGeometry)(unsafe.Pointer(rawRoom))
	return C.int(bool2int(mapgenRoomWithinTheme(room, theme.radius)))
}

//export nox_mapgenRoomFitsNative_521820
func nox_mapgenRoomFitsNative_521820(rawTheme, rawRoom *C.uint8_t) C.int {
	theme := (*mapgenThemeBounds)(unsafe.Pointer(rawTheme))
	room := (*mapgenRoomGeometry)(unsafe.Pointer(rawRoom))
	return C.int(bool2int(mapgenRoomFits(room, theme.radius, mapgenCurrentGrid().at)))
}
