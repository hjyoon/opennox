//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

var inputBindingTokens [11]byte

var inputBindingIDs = inputBindingWindowIdentities{
	gameRoot:      unsafe.Pointer(&inputBindingTokens[0]),
	shellRoot:     unsafe.Pointer(&inputBindingTokens[1]),
	gameList:      unsafe.Pointer(&inputBindingTokens[2]),
	shellList:     unsafe.Pointer(&inputBindingTokens[3]),
	gameListKey:   unsafe.Pointer(&inputBindingTokens[4]),
	shellListKey:  unsafe.Pointer(&inputBindingTokens[10]),
	gameCapture:   unsafe.Pointer(&inputBindingTokens[5]),
	shellCapture:  unsafe.Pointer(&inputBindingTokens[6]),
	shellStartOut: unsafe.Pointer(&inputBindingTokens[7]),
	shellDoneOut:  unsafe.Pointer(&inputBindingTokens[8]),
	shellEntry:    unsafe.Pointer(&inputBindingTokens[9]),
}

func init() {
	gui.RegisterWindowProcC(inputBindingIDs.gameRoot, func(win *gui.Window, ev int, a, b uintptr) uintptr {
		return uintptr(uint32(inputBindingAction(HandleGameInputOptionsEvent_4C3A90, win, int32(ev), a, b)))
	})
	gui.RegisterWindowProcC(inputBindingIDs.shellRoot, func(win *gui.Window, ev int, a, b uintptr) uintptr {
		return uintptr(uint32(inputBindingAction(HandleMenuInputOptionsEvent_4CBE70, win, int32(ev), a, b)))
	})
	gui.RegisterWindowProcC(inputBindingIDs.gameList, func(win *gui.Window, ev int, a, b uintptr) uintptr {
		return uintptr(uint32(gameInputBindings.handleList(win, int32(ev), a, b)))
	})
	gui.RegisterWindowProcC(inputBindingIDs.shellList, func(win *gui.Window, ev int, a, b uintptr) uintptr {
		return uintptr(uint32(shellInputBindings.handleList(win, int32(ev), a, b)))
	})
	listKey := func(win *gui.Window, ev int, a, b uintptr) uintptr {
		return uintptr(uint32(inputBindingKeyProc(win, int32(ev), a, b)))
	}
	gui.RegisterWindowProcC(inputBindingIDs.gameListKey, listKey)
	gui.RegisterWindowProcC(inputBindingIDs.shellListKey, listKey)
	gui.RegisterWindowProcC(inputBindingIDs.gameCapture, func(_ *gui.Window, ev int, a, b uintptr) uintptr {
		return uintptr(uint32(gameInputBindings.handleCapture(int32(ev), a, b)))
	})
	gui.RegisterWindowProcC(inputBindingIDs.shellCapture, func(_ *gui.Window, ev int, a, b uintptr) uintptr {
		return uintptr(uint32(shellInputBindings.handleCapture(int32(ev), a, b)))
	})
	gui.RegisterAnimationProcC(inputBindingIDs.shellEntry, showShellInputBindings)
	gui.RegisterAnimationProcC(inputBindingIDs.shellStartOut, shellInputStartOut)
	gui.RegisterAnimationProcC(inputBindingIDs.shellDoneOut, shellInputDoneOut)
}
