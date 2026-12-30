//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

var inputBindingCallbackTokens [11]byte

var inputBindingABI = inputBindingCallbacks{
	gameWindowProc_4C3A90:     unsafe.Pointer(&inputBindingCallbackTokens[0]),
	shellWindowProc_4CBE70:    unsafe.Pointer(&inputBindingCallbackTokens[1]),
	gameListProc_4C3CD0:       unsafe.Pointer(&inputBindingCallbackTokens[2]),
	shellListProc_4CBF60:      unsafe.Pointer(&inputBindingCallbackTokens[3]),
	gameKeyColumnProc_4C3A60:  unsafe.Pointer(&inputBindingCallbackTokens[4]),
	shellKeyColumnProc_4CC140: unsafe.Pointer(&inputBindingCallbackTokens[10]),
	gameCaptureProc_4C3EB0:    unsafe.Pointer(&inputBindingCallbackTokens[5]),
	shellCaptureProc_4CC170:   unsafe.Pointer(&inputBindingCallbackTokens[6]),
	shellStartOut_4CBB70:      unsafe.Pointer(&inputBindingCallbackTokens[7]),
	shellDoneOut_4CBBB0:       unsafe.Pointer(&inputBindingCallbackTokens[8]),
	shellEntry_4CB880:         unsafe.Pointer(&inputBindingCallbackTokens[9]),
}

func init() {
	gui.RegisterWindowProcC(inputBindingABI.gameWindowProc_4C3A90, func(win *gui.Window, eventCode int, valueWord, detailWord uintptr) uintptr {
		return uintptr(uint32(dispatchInputBindingRootEvent(HandleGameInputOptionsEvent_4C3A90, win, int32(eventCode), valueWord, detailWord)))
	})
	gui.RegisterWindowProcC(inputBindingABI.shellWindowProc_4CBE70, func(win *gui.Window, eventCode int, valueWord, detailWord uintptr) uintptr {
		return uintptr(uint32(dispatchInputBindingRootEvent(HandleMenuInputOptionsEvent_4CBE70, win, int32(eventCode), valueWord, detailWord)))
	})
	gui.RegisterWindowProcC(inputBindingABI.gameListProc_4C3CD0, func(win *gui.Window, eventCode int, valueWord, detailWord uintptr) uintptr {
		return uintptr(uint32(syncGameInputBindingList_4C3CD0(win, int32(eventCode), valueWord, detailWord)))
	})
	gui.RegisterWindowProcC(inputBindingABI.shellListProc_4CBF60, func(win *gui.Window, eventCode int, valueWord, detailWord uintptr) uintptr {
		return uintptr(uint32(syncMenuInputBindingList_4CBF60(win, int32(eventCode), valueWord, detailWord)))
	})
	gui.RegisterWindowProcC(inputBindingABI.gameKeyColumnProc_4C3A60, func(win *gui.Window, eventCode int, valueWord, detailWord uintptr) uintptr {
		return uintptr(uint32(handleBindingKeyColumn_4C3A60(win, int32(eventCode), valueWord, detailWord)))
	})
	gui.RegisterWindowProcC(inputBindingABI.shellKeyColumnProc_4CC140, func(win *gui.Window, eventCode int, valueWord, detailWord uintptr) uintptr {
		return uintptr(uint32(handleMenuBindingKeyColumn_4CC140(win, int32(eventCode), valueWord, detailWord)))
	})
	gui.RegisterWindowProcC(inputBindingABI.gameCaptureProc_4C3EB0, func(_ *gui.Window, eventCode int, keyWord, keyTransition uintptr) uintptr {
		return uintptr(uint32(handleGameBindingCapture_4C3EB0(int32(eventCode), keyWord, keyTransition)))
	})
	gui.RegisterWindowProcC(inputBindingABI.shellCaptureProc_4CC170, func(_ *gui.Window, eventCode int, keyWord, keyTransition uintptr) uintptr {
		return uintptr(uint32(handleMenuBindingCapture_4CC170(int32(eventCode), keyWord, keyTransition)))
	})
	gui.RegisterAnimationProcC(inputBindingABI.shellEntry_4CB880, openShellInputBindings_4CB880)
	gui.RegisterAnimationProcC(inputBindingABI.shellStartOut_4CBB70, startShellInputSlideOut_4CBB70)
	gui.RegisterAnimationProcC(inputBindingABI.shellDoneOut_4CBBB0, finishShellInputSlideOut_4CBBB0)
}
