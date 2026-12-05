package legacy

/*
#include "game4_list_vote_native.h"
*/
import "C"

import (
	"unsafe"
)

func game4SupportNewClass(name *C.char, size, count C.int) *C.nox_alloc_class {
	return (*C.nox_alloc_class)(newGame4SupportClass(C.GoString(name), uintptr(size), int(count)))
}

//export game4_fixture_calloc_go
func game4_fixture_calloc_go(count, size C.size_t) unsafe.Pointer {
	return game4SupportAllocate(uintptr(count), uintptr(size))
}

//export game4_fixture_release_go
func game4_fixture_release_go(p unsafe.Pointer) { game4SupportReleaseMemory(p) }

//export game4_fixture_new_class_go
func game4_fixture_new_class_go(name *C.char, size, count C.int) *C.nox_alloc_class {
	return game4SupportNewClass(name, size, count)
}

// These diagnostic callbacks preserve the real free operation and copy the
// synchronous reference packet before its C stack storage expires.
//
//export game4_reference_free_go
func game4_reference_free_go(p unsafe.Pointer) { game4SupportFree(p) }

//export game4_reference_send_packet_go
func game4_reference_send_packet_go(recipient C.int, packet unsafe.Pointer, size C.int, related unsafe.Pointer, reliable C.int) C.int {
	return C.int(queueVotePacket_4E5390(int32(recipient), C.GoBytes(packet, size)))
}
