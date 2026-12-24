package legacy

/*
#include "GAME4_2.h"
#include "mapgen_decor_records.h"
*/
import "C"

import "unsafe"

//export nox_mapgenPopulateDecorNative_522340
func nox_mapgenPopulateDecorNative_522340(theme, room *C.uint8_t) {
	populateMapgenRoomDecor((*mapgenThemeRecord)(unsafe.Pointer(theme)), (*mapgenRoomRecord)(unsafe.Pointer(room)), nil)
}
