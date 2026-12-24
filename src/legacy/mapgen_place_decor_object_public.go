package legacy

/*
#include "GAME4.h"
#include "GAME4_2.h"
#include "mapgen_decor_records.h"
*/
import "C"

import "unsafe"

//export nox_mapgenPlaceDecorObjectNative_521CB0
func nox_mapgenPlaceDecorObjectNative_521CB0(theme, room *C.uint8_t, entry *C.nox_mapgen_decor_entry_legacy, index C.int) C.int {
	return C.int(bool2int(placeMapgenDecorArchiveObject((*mapgenThemeRecord)(unsafe.Pointer(theme)), (*mapgenRoomRecord)(unsafe.Pointer(room)), entry, int32(index), nil)))
}
