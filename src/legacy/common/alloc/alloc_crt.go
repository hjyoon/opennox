package alloc

/*
#include <stdlib.h>
*/
import "C"

import "unsafe"

// Only memory originating in an external CRT uses these entry points.
func reallocCRT(ptr unsafe.Pointer, size uintptr) unsafe.Pointer {
	return C.realloc(ptr, C.size_t(size))
}

func freeCRT(ptr unsafe.Pointer) {
	C.free(ptr)
}
