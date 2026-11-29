//go:build !cgo

package server

import "unsafe"

func callForeignObjectXfer(unsafe.Pointer, *Object, unsafe.Pointer) int32 {
	panic("unregistered native object transfer callback")
}
