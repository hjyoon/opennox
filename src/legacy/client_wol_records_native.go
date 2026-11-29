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

const wolQueueSize = 23

//export sub_41DA10
func sub_41DA10(index C.int) C.int {
	offset := uintptr(58132 + 16*int(index))
	queue := (*[wolQueueSize]uint16)(*memmap.PtrPtr(0x587000, offset))
	if queue != nil {
		clear(queue[:])
		*memmap.PtrUint32(0x587000, offset+4) = 0
	}
	return 0
}

//export sub_41DA70
func sub_41DA70(index C.int, event C.short) C.int {
	offset := uintptr(58132 + 16*int(index))
	queue := (*[wolQueueSize]uint16)(*memmap.PtrPtr(0x587000, offset))
	if queue != nil {
		count := memmap.PtrUint32(0x587000, offset+4)
		if *count < wolQueueSize {
			queue[*count] = uint16(event)
			(*count)++
			return 16 * index
		}
	}
	result := sub_41E300(11)
	if result != 0 {
		legacyWords.dword_5d4594_2660652 = 0
	}
	return C.int(result)
}

//export sub_4207E0
func sub_4207E0() unsafe.Pointer {
	return *memmap.PtrPtr(0x5D4594, 534812)
}

//export nox_xxx_officialStringCmp_41FDE0
func nox_xxx_officialStringCmp_41FDE0() C.int { return C.int(restoreOfficialWOLRecord()) }
