//go:build safe && cgo

package alloc

/*
#include <stdlib.h>
*/
import "C"

import "unsafe"

// C AddressSanitizer tracks individual CRT allocations and their red zones.
func callocHeap(count, size uintptr) unsafe.Pointer {
	ptr := C.calloc(C.size_t(count), C.size_t(size))
	if ptr != nil {
		allocMu.Lock()
		allocs[ptr] = count * size
		allocMu.Unlock()
	}
	return ptr
}
