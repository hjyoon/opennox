package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export sub_54BA60
func sub_54BA60(first, second C.uintptr_t, d1, d2 C.int) C.int {
	return legacyMapgenLayout.connectRoomsWithHalls(uintptr(first), uintptr(second), int32(d1), int32(d2))
}

//export sub_54B810
func sub_54B810(first, second C.uintptr_t, a *C.int, b *C.int2, width C.int) C.int {
	return legacyMapgenLayout.connectVerticalHall_54B810(uintptr(first), uintptr(second),
		(*mapgenPrefabIntPoint5262F0)(unsafe.Pointer(a)), (*mapgenPrefabIntPoint5262F0)(unsafe.Pointer(b)), int32(width))
}

//export sub_54BB20
func sub_54BB20(first, second C.uintptr_t, a *C.int, b *C.uint32_t, width C.int) C.int {
	return legacyMapgenLayout.connectHorizontalHall_54BB20(uintptr(first), uintptr(second),
		(*mapgenPrefabIntPoint5262F0)(unsafe.Pointer(a)), (*mapgenPrefabIntPoint5262F0)(unsafe.Pointer(b)), int32(width))
}

//export sub_54BD90
func sub_54BD90(first, second C.uintptr_t, a, b *C.int, width C.int) C.int {
	return legacyMapgenLayout.connectNorthPrefabElbow_54BD90(uintptr(first), uintptr(second),
		(*mapgenPrefabIntPoint5262F0)(unsafe.Pointer(a)), (*mapgenPrefabIntPoint5262F0)(unsafe.Pointer(b)), int32(width))
}

//export sub_54BF20
func sub_54BF20(first, second C.uintptr_t, a, b *C.int, width C.int) C.int {
	return legacyMapgenLayout.connectSouthPrefabElbow_54BF20(uintptr(first), uintptr(second),
		(*mapgenPrefabIntPoint5262F0)(unsafe.Pointer(a)), (*mapgenPrefabIntPoint5262F0)(unsafe.Pointer(b)), int32(width))
}

//export sub_54B2D0
func sub_54B2D0(prefabRaw *C.uint8_t, direction C.int, candidateRaw *C.uint8_t) C.int {
	prefab := (*mapgenThemePrefabRecord)(unsafe.Pointer(prefabRaw))
	candidate := (*mapgenRoomRecord)(unsafe.Pointer(candidateRaw))
	return legacyMapgenLayout.connectPrefabToRoom_54B2D0(prefab, direction, candidate)
}
