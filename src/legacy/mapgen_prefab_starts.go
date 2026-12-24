package legacy

/*
#include "GAME4_2.h"

*/
import "C"

import "unsafe"

//export sub_525DF0
func sub_525DF0(raw *C.uint8_t) {
	legacyMapgenLayout.preparePrefabStarts((*mapgenPrefabTheme)(unsafe.Pointer(raw)))
}
