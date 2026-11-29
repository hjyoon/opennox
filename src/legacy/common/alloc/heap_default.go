//go:build !safe || !cgo

package alloc

import "unsafe"

func callocHeap(count, size uintptr) unsafe.Pointer {
	return callocNative(count, size)
}
