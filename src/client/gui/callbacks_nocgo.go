//go:build !cgo

package gui

import "unsafe"

var (
	wrapWindowProc        func(unsafe.Pointer) nativeWindowProc
	wrapWindowInitializer func(unsafe.Pointer) nativeWindowProc
	wrapWindowDraw        func(unsafe.Pointer) WindowDrawFunc
	wrapWindowTooltip     func(unsafe.Pointer) nativeWindowTooltip
)

func callForeignAnimationProc(unsafe.Pointer) int {
	panic("unregistered native animation callback")
}

func callForeignAnimationDoneIn(unsafe.Pointer) {
	panic("unregistered native animation completion callback")
}
