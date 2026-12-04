package legacy

/*
#include "GAME1_1.h"
#include <stdlib.h>

typedef const char wol_const_char_t;
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type wolEndpointPort = C.uint16_t

func init() { wolFreeForeignRecord = func(record unsafe.Pointer) { C.free(record) } }

//export sub_41EC30
func sub_41EC30() C.int { return C.int(clearWOLChannelEntries_41EC30()) }

//export sub_41F4B0
func sub_41F4B0() C.int { return C.int(clearWOLGameRecords_41F4B0()) }

//export sub_41F790
func sub_41F790(name *C.wol_const_char_t) *C.uint32_t {
	if name == nil {
		return nil
	}
	return (*C.uint32_t)(unsafe.Pointer(findWOLGameRecord_41F790(alloc.GoString((*byte)(unsafe.Pointer(name))))))
}

//export sub_41F800
func sub_41F800(name *C.wol_const_char_t) unsafe.Pointer {
	if game := sub_41F790(name); game != nil {
		return (*wolGameListNode)(unsafe.Pointer(game)).Record
	}
	return nil
}

//export sub_41D650
func sub_41D650() C.int { RequestWOLGameListingUpdate_41D650(); return 0 }

//export sub_41D670
func sub_41D670(_ *C.char) C.int { return C.int(requestWOLLadder()) }

//export sub_41D6C0
func sub_41D6C0() C.int { return C.int(reportWOLLadder()) }

//export sub_420230
func sub_420230(address *C.char, port *C.uint16_t) C.int {
	return C.int(wolLadderEndpoint((*byte)(unsafe.Pointer(address)), (*uint16)(unsafe.Pointer(port))))
}

//export sub_420360
func sub_420360(address *C.char, port *C.uint16_t) C.int {
	return C.int(wolGameresEndpoint((*byte)(unsafe.Pointer(address)), (*uint16)(unsafe.Pointer(port))))
}

func wolReadEndpoint(endpoint *wolServiceEntry, address *C.char, port *C.uint16_t) bool {
	return wolReadNativeEndpoint(endpoint, (*byte)(unsafe.Pointer(address)), (*uint16)(unsafe.Pointer(port)))
}
