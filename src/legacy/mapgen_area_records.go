package legacy

/*
#include "GAME4_2.h"
#include "cgo_const.h"

*/
import "C"

import "unsafe"

//export sub_5268F0
func sub_5268F0(name *C.nox_cgo_const_char) C.int {
	if name == nil {
		return -1
	}
	return C.int(mapgenFindAreaRecord(GoStringP(unsafe.Pointer(name))))
}

//export sub_526AA0
func sub_526AA0(index C.int) *C.char {
	return (*C.char)(unsafe.Pointer(mapgenAreaRecordAt_526AA0(int32(index))))
}

//export sub_526950
func sub_526950() C.uintptr_t { return C.uintptr_t(allocateMapgenAreaRecords_526950()) }

//export sub_526A90
func sub_526A90() { freeMapgenAreaRecords_526A90() }
