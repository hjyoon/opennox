package legacy

import "unsafe"

func Sub_446780()         { closeMOTD() }
func Sub_460660()         { cancelQuickbarInputDrag() }
func Sub_4AD9B0(skip int) { closeInGameOptions(int32(skip) != 0) }

// ServerOptionsWindow_6D3D70 exposes the window from the original PE32 pointer slot.
func ServerOptionsWindow_6D3D70() unsafe.Pointer {
	return unsafe.Pointer(serverWindows.options)
}
