package legacy

import "unsafe"

func CloseMOTDWindow_446780()    { closeMOTD() }
func CancelQuickbarDrag_460660() { cancelQuickbarInputDrag() }

func CloseInGameOptions_4AD9B0(skipApply int) {
	closeInGameOptions_4AD9B0(int32(skipApply) != 0)
}

// ServerOptionsWindow_6D3D70 exposes the window from the original PE32 pointer slot.
func ServerOptionsWindow_6D3D70() unsafe.Pointer {
	return unsafe.Pointer(serverWindows.options)
}
