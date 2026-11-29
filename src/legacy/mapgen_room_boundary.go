package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_mapgenGenerateRoomNative_524E00
func nox_mapgenGenerateRoomNative_524E00(theme, raw *C.uint8_t) {
	if theme == nil || raw == nil {
		return
	}
	ranked := (*mapgenRankedRoom)(unsafe.Pointer(raw))
	if ranked.flags&2 != 0 {
		return
	}
	surface := mapgenResolveWallFloor(C.uint32_t(sub_5244D0(C.int(ranked.decor))))
	if surface == nil {
		return
	}
	nox_mapgenGenerateWallFloorNative_524680(theme, raw, surface)
	sub_526CA0(&surface.wall_name[0])
	mapgenPlaceRoomBoundary((*mapgenRoomGeometry)(unsafe.Pointer(raw)))

	sub_526C80(0)
	mapgenVisitRoomNeighbors(raw, func(neighbor *C.uint8_t, direction C.int) {
		mapgenReserveAdjacent(raw, neighbor, direction)
	})
	sub_526C80(1)
	nox_mapgenGenerateDoorsNative_525510(theme, raw)
}

//export nox_xxx_gen_524E00
func nox_xxx_gen_524E00(theme, room C.int) {
	nox_mapgenGenerateRoomNative_524E00(mapgenThemeByToken(theme), mapgenThemeByToken(room))
}

//export nox_mapgenReserveAdjacentNative_524FB0
func nox_mapgenReserveAdjacentNative_524FB0(raw, other *C.uint8_t, direction C.int) C.int {
	return mapgenReserveAdjacent(raw, other, direction)
}

//export sub_524FB0
func sub_524FB0(room, neighbor, direction C.int) C.int {
	return nox_mapgenReserveAdjacentNative_524FB0(mapgenThemeByToken(room), mapgenThemeByToken(neighbor), direction)
}

//export sub_5253B0
func sub_5253B0(raw *C.float) C.int {
	return mapgenWallJunction(raw)
}
