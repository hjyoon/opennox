package legacy

/*
#include "GAME4_2.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

//export nox_mapgenInitialPrefabsWithCallback_525D20
func nox_mapgenInitialPrefabsWithCallback_525D20(theme *C.uint8_t, callback C.nox_mapgen_prefab_room_cb_525d20) C.int {
	if theme == nil || callback == nil {
		return 0
	}
	prefabTheme := (*mapgenPrefabTheme)(unsafe.Pointer(theme))
	return C.int(bool2int(legacyMapgenLayout.initialPrefabs(prefabTheme, nil, func(prefab *mapgenThemePrefabRecord) bool {
		return ccall.CallIntPtr2(unsafe.Pointer(callback), unsafe.Pointer(theme), unsafe.Pointer(prefab)) != 0
	})))
}

//export nox_xxx_mapGen_InPrefab1_525D20
func nox_xxx_mapGen_InPrefab1_525D20(theme *C.uint8_t) C.int {
	return C.int(bool2int(legacyMapgenLayout.placeInitialPrefabs((*mapgenPrefabTheme)(unsafe.Pointer(theme)), nil)))
}
