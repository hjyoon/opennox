//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

var shellOptionsTokens [4]byte

var shellOptionsIDs = shellOptionsIdentities{
	proc:        unsafe.Pointer(&shellOptionsTokens[0]),
	startOut:    unsafe.Pointer(&shellOptionsTokens[1]),
	doneOut:     unsafe.Pointer(&shellOptionsTokens[2]),
	keyboardOut: unsafe.Pointer(&shellOptionsTokens[3]),
}

func init() {
	gui.RegisterWindowProcC(shellOptionsIDs.proc, func(_ *gui.Window, event int, a, b uintptr) uintptr {
		return uintptr(uint32(shellMenuOptionsEvent(event, a, b)))
	})
	gui.RegisterAnimationProcC(shellOptionsIDs.startOut, func() int32 { return int32(StartOptionsMenuSlideOut_4AA9C0()) })
	gui.RegisterAnimationProcC(shellOptionsIDs.doneOut, func() int32 { return int32(FinishOptionsMenuSlideOut_4AAA10()) })
	gui.RegisterAnimationProcC(shellOptionsIDs.keyboardOut, shellOptionsKeyboardOut_4AB0C0)
}
