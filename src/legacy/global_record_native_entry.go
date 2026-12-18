package legacy

/*
#include "GAME1_1.h"
typedef const char global_record_const_char_t;
*/
import "C"

import (
	"unsafe"
)

//export sub_41FA40
func sub_41FA40() *C.char {
	return (*C.char)(unsafe.Pointer(wolLoginNameBuffer_656E78()))
}

//export sub_41FA50
func sub_41FA50(source *C.global_record_const_char_t) {
	storeWOLLoginName_41FA50((*byte)(unsafe.Pointer(source)))
}

//export sub_41FBE0
func sub_41FBE0(first, second **C.global_record_const_char_t) C.int {
	return C.int(readWOLLoginRecordFields_41FBE0(unsafe.Pointer(first), unsafe.Pointer(second)))
}

//export sub_4200E0
func sub_4200E0() C.int {
	return C.int(int32(wolProductSKU_4200E0()))
}

//export sub_420100
func sub_420100() C.int {
	return C.int(wolLobbyProductID_420100())
}
