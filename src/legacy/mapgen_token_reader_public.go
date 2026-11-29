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
	return C.int(mapgenReadPlainInto(unsafe.Pointer(file), (*byte)(unsafe.Pointer(dest))))
}

func mapgenReadPlainToken(file *C.FILE, put func(int, byte)) C.int {
	return C.int(mapgenReadPlain(unsafe.Pointer(file), put))
}

//export nox_xxx_mapGenReadLine_51E540
func nox_xxx_mapGenReadLine_51E540(file *C.FILE, dest *C.uint8_t) C.int {
	return C.int(mapgenReadToken(unsafe.Pointer(file), (*byte)(unsafe.Pointer(dest))))
}
