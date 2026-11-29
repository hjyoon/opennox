//go:build cgo

package gui

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

func wrapWindowProc(addr unsafe.Pointer) nativeWindowProc {
	return func(win *Window, event int, a, b uintptr) uintptr {
		return uintptr(uint32(ccall.CallWindowProc(addr, win.C(), event, a, b)))
	}
}

func wrapWindowInitializer(addr unsafe.Pointer) nativeWindowProc {
	return func(win *Window, event int, a, b uintptr) uintptr {
		return ccall.CallUPtrPtrIntUPtr2(addr, win.C(), event, a, b)
	}
}

func wrapWindowDraw(addr unsafe.Pointer) WindowDrawFunc {
	return func(win *Window, draw *WindowData) int {
		return ccall.CallWindowDraw(addr, win.C(), draw.C())
	}
}

func wrapWindowTooltip(addr unsafe.Pointer) nativeWindowTooltip {
	return func(win *Window, draw *WindowData, pos uintptr) {
		ccall.CallWindowTooltip(addr, win.C(), draw.C(), pos)
	}
}

func callForeignAnimationProc(addr unsafe.Pointer) int {
	return ccall.CallIntVoid(addr)
}

func callForeignAnimationDoneIn(addr unsafe.Pointer) {
	ccall.CallVoidVoid(addr)
}
