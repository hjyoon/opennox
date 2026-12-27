package legacy

/*
#include "GAME4_2.h"
#include "GAME3_2.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/types"
)

//export nox_mapgenPointOccupiedNative_5227B0
func nox_mapgenPointOccupiedNative_5227B0(room *C.uint8_t, point *C.float) C.int {
	if room == nil || point == nil {
		return 0
	}
	return C.int(bool2int(mapGenRoomOccupied5227B0((*mapgenRoomRecord)(unsafe.Pointer(room)), (*types.Pointf)(unsafe.Pointer(point)))))
}

//export sub_5227B0
func sub_5227B0(room *C.uint8_t, point *C.float) C.int {
	return nox_mapgenPointOccupiedNative_5227B0(room, point)
}

//export sub_5226D0
func sub_5226D0(room *C.uint8_t, scale C.float, point *C.float2) C.int {
	return C.int(bool2int(mapgenFindRoomPoint((*mapgenRoomRecord)(unsafe.Pointer(room)), float32(scale), (*types.Pointf)(unsafe.Pointer(point)))))
}

//export nox_xxx_mapGenMakeMonsterInRoom_522810
func nox_xxx_mapGenMakeMonsterInRoom_522810(room *C.uint8_t, name *C.char) *C.nox_object_t {
	if room == nil || name == nil {
		return nil
	}
	return asObjectC(spawnMapgenRoomMonster((*mapgenRoomRecord)(unsafe.Pointer(room)), GoString(name), nil))
}

//export sub_4D3FF0
func sub_4D3FF0(direction C.int) C.int {
	return C.int(mapgenOrientationDirection_4D3FF0(int32(direction)))
}

//export nox_mapgenOrientObjNative_527C60
func nox_mapgenOrientObjNative_527C60(unit *C.nox_object_t, direction C.int) C.int {
	return C.int(bool2int(orientMapgenObject(asObjectS(unit), int32(direction))))
}

//export nox_xxx_mapGenOrientObj_527C60
func nox_xxx_mapGenOrientObj_527C60(token, direction C.int) C.int {
	unit := resolveMapgenPointer(uintptr(uint32(token)))
	return nox_mapgenOrientObjNative_527C60((*C.nox_object_t)(unit), direction)
}
