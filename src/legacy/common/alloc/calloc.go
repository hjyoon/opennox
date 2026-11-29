package alloc

import "unsafe"

// CallocC preserves nullable C allocation and a freeable zero-size owner.
func CallocC(count, size uintptr) unsafe.Pointer {
	return callocHeap(count, size)
}
