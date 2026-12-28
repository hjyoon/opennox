package legacy

/*
#include <stdlib.h>
#include "GAME1_1.h"
#include "stats_end_native.h"

typedef const char nox_stats_const_name_t;
typedef const void* nox_stats_const_data_t;
*/
import "C"

import (
	"slices"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type nativeStatsField struct {
	name   [4]byte
	kind   uint16
	length uint16
	data   unsafe.Pointer
	next   *nativeStatsField
}

//export nox_xxx_net_4263C0
func nox_xxx_net_4263C0() C.int { return C.int(flushStatsReport4263C0()) }

//export nox_stats_session_report_native
func nox_stats_session_report_native(mode C.int) C.int {
	return C.int(sendSessionStatsReport(int32(mode)))
}

//export nox_stats_field_native_prepend
func nox_stats_field_native_prepend(head unsafe.Pointer, name *C.nox_stats_const_name_t, kind, length C.uint16_t, data C.nox_stats_const_data_t) unsafe.Pointer {
	var tag [4]byte
	for i := range tag {
		unit := *(*byte)(unsafe.Add(unsafe.Pointer(name), i))
		if unit == 0 {
			break
		}
		tag[i] = unit
	}
	field := (*nativeStatsField)(C.calloc(1, C.size_t(unsafe.Sizeof(nativeStatsField{}))))
	field.name = tag
	if kind == 7 {
		length = C.uint16_t(alloc.StrLen((*byte)(data)) + 1)
	}
	payload := unsafe.Slice((*byte)(data), int(length))
	field.kind, field.length = uint16(kind), uint16(len(payload))
	// The C caller owns even a zero-length field until it finishes the list.
	field.data = C.calloc(1, C.size_t(max(len(payload), 1)))
	copy(unsafe.Slice((*byte)(field.data), len(payload)), payload)
	field.next = (*nativeStatsField)(head)
	return unsafe.Pointer(field)
}

//export nox_stats_packet_native_finish
func nox_stats_packet_native_finish(head unsafe.Pointer, length, sequence *C.uint32_t) *C.uint16_t {
	fields := (*nativeStatsField)(head)
	var ordered []statsField
	for field := fields; field != nil; field = field.next {
		payload := unsafe.Slice((*byte)(field.data), int(field.length))
		ordered = append(ordered, statsField{name: field.name, kind: field.kind, data: payload})
	}
	packet := statsSerializeFields(slices.All(ordered), (*uint32)(unsafe.Pointer(length)))
	out := C.calloc(1, C.size_t(len(packet)))
	copy(unsafe.Slice((*byte)(out), len(packet)), packet)
	*sequence++
	for fields != nil {
		next := fields.next
		C.free(fields.data)
		C.free(unsafe.Pointer(fields))
		fields = next
	}
	return (*C.uint16_t)(out)
}
