package legacy

import "unsafe"

func Sub_446780()         { closeMOTD() }
func Sub_460660()         { cancelQuickbarInputDrag() }
func Sub_4AD9B0(skip int) { closeInGameOptions(int32(skip) != 0) }

func Get_dword_5d4594_1046492() unsafe.Pointer {
	return unsafe.Pointer(serverWindows.options)
}
