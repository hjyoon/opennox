package legacy

/*
#include <stdlib.h>
#include "GAME1_2.h"

*/
import "C"

import "unsafe"

//export sub_42AAA0
func sub_42AAA0(seed *C.int) C.double {
	return C.double(statsNextRandom_42AAA0((*int32)(unsafe.Pointer(seed))))
}

//export sub_42A970
func sub_42A970(input, output *C.uint8_t, length *C.int) C.int {
	data := unsafe.Slice((*byte)(unsafe.Pointer(input)), max(0, int(*length)))
	encoded := compressWestwoodStatsRLE_42A970(data)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(output)), len(encoded)), encoded)
	*length = C.int(len(encoded))
	return *length
}

//export sub_42AC50
func sub_42AC50(input *C.uint8_t, length *C.size_t) *C.uint8_t {
	// This ABI passes a 32-bit length slot on each architecture.
	word := (*uint32)(unsafe.Pointer(length))
	if int32(*word) < 15 {
		*word = ^uint32(1)
		return nil
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(input)), int(*word))
	encoded := encodeWestwoodStatsBlock_42AC50(data, statsPacketUnixTime)
	out := C.calloc(1, C.size_t(len(encoded)))
	if out == nil {
		return nil
	}
	copy(unsafe.Slice((*byte)(out), len(encoded)), encoded)
	*word = uint32(len(encoded))
	return (*C.uint8_t)(out)
}

//export sub_42A8B0
func sub_42A8B0(input *C.uint8_t, length *C.int) *C.uint16_t {
	if length == nil || input == nil && *length > 0 {
		return nil
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(input)), max(0, int(*length)))
	packet := buildWestwoodStatsEnvelope_42A8B0(data)
	if packet == nil {
		*length = -2
		return nil
	}
	ptr := C.calloc(1, C.size_t(len(packet)))
	if ptr == nil {
		return nil
	}
	copy(unsafe.Slice((*byte)(ptr), len(packet)), packet)
	*length = C.int(len(packet))
	return (*C.uint16_t)(ptr)
}
