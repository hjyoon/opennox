package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_mapgenClosestRoomsNative_526550
func nox_mapgenClosestRoomsNative_526550(raw *C.uint8_t, direction C.int) *C.uint8_t {
	if raw == nil || direction < 0 || direction >= mapgenPrefabDirections5262F0 {
		return nil
	}
	prefab := (*mapgenThemePrefabRecord)(unsafe.Pointer(raw))
	return (*C.uint8_t)(unsafe.Pointer(mapgenClosestPrefabRooms(prefab.markers[direction], direction)))
}

//export sub_526550
func sub_526550(prefab, direction C.int) C.int {
	first := nox_mapgenClosestRoomsNative_526550(mapgenThemeByToken(prefab), direction)
	return C.int(mapgenRankedRoomToken((*mapgenRankedRoom)(unsafe.Pointer(first))))
}

//export nox_mapgenConnectPrefabsWithCallback_5266F0
func nox_mapgenConnectPrefabsWithCallback_5266F0(theme *C.uint8_t, callback C.nox_mapgen_prefab_connect_cb_5266f0) C.int {
	if theme == nil || callback == nil {
		return 0
	}
	prefabTheme := (*mapgenPrefabTheme)(unsafe.Pointer(theme))
	return C.int(bool2int(mapgenConnectPrefabs(prefabTheme, func(prefab *mapgenThemePrefabRecord, side C.int, candidate *mapgenRankedRoom) bool {
		return callPrefabConnector(callback, (*C.uint8_t)(unsafe.Pointer(prefab)), side,
			(*C.uint8_t)(unsafe.Pointer(candidate))) != 0
	})))
}

//export nox_xxx_mapGen_InPrefab2_5266F0
func nox_xxx_mapGen_InPrefab2_5266F0(theme *C.uint8_t) C.int {
	return C.int(bool2int(connectMapgenPrefabs((*mapgenPrefabTheme)(unsafe.Pointer(theme)))))
}
