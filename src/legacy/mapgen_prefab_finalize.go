package legacy

/*
#include "GAME4_2.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

//export nox_mapgenPlacePrefabsWithCallback_526830
func nox_mapgenPlacePrefabsWithCallback_526830(theme *C.uint8_t, callback C.nox_mapgen_prefab_finalize_cb_526830) C.int {
	if theme == nil || callback == nil {
		return 0
	}
	prefabTheme := (*mapgenPrefabTheme)(unsafe.Pointer(theme))
	mapgenVisitPlacedPrefabs(prefabTheme, func(prefab *mapgenThemePrefabRecord) {
		foreach := resolveMapgenPointer(uintptr(prefab.foreach))
		room := mapgenRankedRoomByToken(prefab.room)
		ccall.CallVoidPtr4(unsafe.Pointer(callback), unsafe.Pointer(theme), unsafe.Pointer(prefab),
			foreach, unsafe.Pointer(room))
	})
	return 1
}

//export nox_xxx_mapGenPlacePrefabs_526830
func nox_xxx_mapGenPlacePrefabs_526830(theme *C.uint8_t) C.int {
	return C.int(bool2int(placeMapgenPrefabs((*mapgenThemeRecord)(unsafe.Pointer(theme)))))
}
