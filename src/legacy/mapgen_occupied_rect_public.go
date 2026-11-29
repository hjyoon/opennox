package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/types"
)

func mapGenOccupiedRectHead(room *C.uint8_t) *uint32 {
	return mapgenRoomRectList(unsafe.Pointer(room))
}

//export nox_mapgenAddOccupiedRectNative_521BC0
func nox_mapgenAddOccupiedRectNative_521BC0(room *C.uint8_t, pos *C.float2, width, height C.float) *C.nox_mapgen_occupied_rect_legacy {
	rect := addMapgenOccupiedRect(unsafe.Pointer(room), (*types.Pointf)(unsafe.Pointer(pos)), float32(width), float32(height))
	return (*C.nox_mapgen_occupied_rect_legacy)(unsafe.Pointer(rect))
}

//export sub_521BC0
func sub_521BC0(roomToken C.int, pos *C.float2, width, height C.float) *C.float {
	room := (*C.uint8_t)(resolveMapgenPointer(uintptr(uint32(roomToken))))
	return (*C.float)(unsafe.Pointer(nox_mapgenAddOccupiedRectNative_521BC0(room, pos, width, height)))
}

//export nox_mapgenClearTransientOccupiedRectsNative_521C10
func nox_mapgenClearTransientOccupiedRectsNative_521C10(room *C.uint8_t) *C.uint32_t {
	if room != nil {
		mapGenClearTransientOccupiedRects521C10(mapgenRoomRectList(unsafe.Pointer(room)), mapGenResolveOccupiedRect, mapGenReleaseOccupiedRect)
	}
	return nil
}

//export sub_521C10
func sub_521C10(roomToken C.int) *C.uint32_t {
	room := (*C.uint8_t)(resolveMapgenPointer(uintptr(uint32(roomToken))))
	return nox_mapgenClearTransientOccupiedRectsNative_521C10(room)
}

//export sub_521EB0
func sub_521EB0(room *C.uint8_t, rect *C.nox_mapgen_occupied_rect_legacy) C.int {
	if room == nil || rect == nil {
		return 0
	}
	return C.int(bool2int(mapGenOccupiedRectInside521EB0(mapGenRoomBounds5226D0(room),
		(*mapGenOccupiedRect5227B0)(unsafe.Pointer(rect)).bounds)))
}

//export nox_mapgenOccupiedRectsIntersectNative_521F10
func nox_mapgenOccupiedRectsIntersectNative_521F10(room *C.uint8_t, rect *C.nox_mapgen_occupied_rect_legacy) *C.nox_mapgen_occupied_rect_legacy {
	if room == nil || rect == nil {
		return nil
	}
	match := mapGenOccupiedRectsIntersect521F10(*mapgenRoomRectList(unsafe.Pointer(room)),
		(*mapGenOccupiedRect5227B0)(unsafe.Pointer(rect)), mapGenResolveOccupiedRect)
	return (*C.nox_mapgen_occupied_rect_legacy)(unsafe.Pointer(match))
}
