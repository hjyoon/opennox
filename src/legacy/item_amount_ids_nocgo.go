//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var itemAmountTokens [3]byte
var itemAmountProc = struct{ pointer, draw, controls unsafe.Pointer }{
	unsafe.Pointer(&itemAmountTokens[0]), unsafe.Pointer(&itemAmountTokens[1]), unsafe.Pointer(&itemAmountTokens[2]),
}

func init() {
	gui.RegisterWindowProcC(itemAmountProc.pointer, func(win *gui.Window, event int, a, _ uintptr) uintptr {
		return uintptr(uint32(itemAmountPointerEvent_4BFDD0(win, int32(event), a)))
	})
	gui.RegisterWindowProcC(itemAmountProc.controls, func(win *gui.Window, event int, a, b uintptr) uintptr {
		if event == 16391 {
			HandleItemAmountButton_4C01C0(win, event, AsWindowP(alloc.PointerFromNativeWord(a)), b)
		}
		return 0
	})
	gui.RegisterWindowDrawC(itemAmountProc.draw, func(win *gui.Window, _ *gui.WindowData) int {
		return int(drawItemAmountDialog_4C0030(win))
	})
}
