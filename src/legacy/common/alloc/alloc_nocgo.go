//go:build !cgo

package alloc

import "unsafe"

func reallocCRT(_ unsafe.Pointer, _ uintptr) unsafe.Pointer {
	panic("realloc of external CRT memory requires cgo")
}

func freeCRT(_ unsafe.Pointer) {
	panic("free of external CRT memory requires cgo")
}
