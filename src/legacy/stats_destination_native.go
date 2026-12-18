package legacy

/*
#include "GAME1_2.h"
*/
import "C"

import (
	"unsafe"
)

//export sub_4282D0
func sub_4282D0(address *C.char, port C.int) *C.char {
	field := unsafe.Slice((*byte)(unsafe.Pointer(address)), statsServerAddressSize)
	return (*C.char)(unsafe.Pointer(setStatsDestination_4282D0(field, int32(port))))
}
