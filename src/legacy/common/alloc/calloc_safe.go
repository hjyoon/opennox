//go:build safe

package alloc

import "unsafe"

// CallocC is the safe C entry's nullable allocation, including a freeable
// zero-size owner.
func CallocC(count, size uintptr) unsafe.Pointer {
	return callocHeap(count, size)
}
