package legacy

/*
#include "GAME1_1.h"
typedef const char global_record_const_char_t;
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_41DA10
func sub_41DA10(index C.int) C.int { return C.int(resetWOLStateQueue_41DA10(int32(index))) }

//export sub_41DA70
func sub_41DA70(index C.int, event C.short) C.int {
	return C.int(enqueueWOLStateEvent_41DA70(int32(index), int16(event)))
}

//export sub_4207E0
func sub_4207E0() unsafe.Pointer {
	return *memmap.PtrPtr(0x5D4594, wolSessionRecordPointerOffset_656EB0)
}

//export nox_xxx_officialStringCmp_41FDE0
func nox_xxx_officialStringCmp_41FDE0() C.int { return C.int(restoreWOLSessionRecord_41FDE0()) }
