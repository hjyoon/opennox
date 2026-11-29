package legacy

/*
#include <stddef.h>
*/
import "C"

import "unsafe"

// The native Mapgen graph and its transferred fixture records share the
// scoped GAME4 allocation owner.
//
//export nox_mapgen_alloc_memory
func nox_mapgen_alloc_memory(count, size C.size_t) unsafe.Pointer {
	return allocateMapgenMemory(uintptr(count), uintptr(size))
}

//export nox_mapgen_release_memory
func nox_mapgen_release_memory(ptr unsafe.Pointer) {
	game4SupportReleaseMemory(ptr)
}

func mapgenHighFixtureMemory() func() {
	return game4SupportHighFixtureMemory()
}
