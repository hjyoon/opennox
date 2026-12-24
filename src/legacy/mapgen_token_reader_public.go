package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export sub_51E630
func sub_51E630(file *C.FILE) C.int {
	return C.int(mapGenCommentLine51E630(func(value *byte) int32 {
		return mapGenTokenReadByte(unsafe.Pointer(file), value)
	}, mapGenTokenNextLine))
}

//export sub_51E570
func sub_51E570(file *C.FILE, dest *C.uint8_t) C.int {
	return C.int(legacyMapgenThemeReader(unsafe.Pointer(file)).readPlainInto((*byte)(unsafe.Pointer(dest))))
}

//export nox_xxx_mapGenReadLine_51E540
func nox_xxx_mapGenReadLine_51E540(file *C.FILE, dest *C.uint8_t) C.int {
	return C.int(legacyMapgenThemeReader(unsafe.Pointer(file)).readTokenInto((*byte)(unsafe.Pointer(dest))))
}
