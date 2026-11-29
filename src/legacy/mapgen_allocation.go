package legacy

/*
#include <stddef.h>
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// The native Mapgen graph and its transferred fixture records share the
// scoped GAME4 allocation owner.
//
//export nox_mapgen_alloc_memory
func nox_mapgen_alloc_memory(count, size C.size_t) unsafe.Pointer {
	c, s := uintptr(count), uintptr(size)
	// Preserve native calloc's zero/overflow result before a diagnostic high
	// allocator converts count to Go int. Such allocations carry no high
	// pointer witness and use the shared nullable allocation.
	if c == 0 || s == 0 || c > uintptr(^uint(0)>>1) || c > ^uintptr(0)/s {
		return alloc.CallocC(c, s)
	}
	return game4SupportAllocate(c, s)
}

//export nox_mapgen_release_memory
func nox_mapgen_release_memory(ptr unsafe.Pointer) {
	game4SupportReleaseMemory(ptr)
}

func mapgenHighFixtureMemory() func() {
	return game4SupportHighFixtureMemory()
}
