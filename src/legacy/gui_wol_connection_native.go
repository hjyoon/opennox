package legacy

/*
#include "GAME1_2.h"
#include "client__gui__window.h"
#include "client__shell__noxworld.h"

*/
import "C"

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func wolWindowString(id string, line int32) *wchar2_t {
	const file = `C:\NoxPost\src\client\shell\noxworld.c`
	return nox_strman_loadString_40F1D0(internCStr(id), nil, internCStr(file), line)
}

func wolSetHeading(win *nox_window, text *wchar2_t) {
	nox_window_call_field_94_fnc(win, 16385, uintptr(unsafe.Pointer(text)), 0, nil, 0)
}

//export sub_4383A0
func sub_4383A0() C.int {
	if wndIsShown_nox_xxx_wndIsShown_46ACC0(wolWindows.filter) == 0 {
		nox_window_set_hidden(wolWindows.filter, 1)
		sub_489870()
	}
	nox_window_set_hidden(wolWindows.gameList, 0)
	nox_window_set_hidden(wolWindows.mapPanel, 1)
	nox_window_set_hidden(wolWindows.regionPanel, 1)
	sub_46AD20(wolWindows.root, 10006, 10007, 1)
	sub_46ACE0(wolWindows.root, 10047, 10051, 0)
	wolSetHeading(wolWindows.heading, wolWindowString("ListJoinServer", 418))
	SetLobbyListViewState_438450(ConnectionMode_43AF70() == 1)
	return 0
}

//export sub_438770
func sub_438770() C.int { return C.int(bool2int(UpdateServerBrowserConnection_438770())) }

//export sub_438BD0
func sub_438BD0() C.int { return C.int(showWOLConnectionError_438BD0()) }

//export sub_43A810
func sub_43A810() { showLobbyMapPanel_43A810() }

func showLobbyMapPanel_43A810() {
	nox_window_set_hidden(wolWindows.mapPanel, 0)
	nox_window_set_hidden(wolWindows.regionPanel, 1)
	region := C.int(LobbySelectedRegion_59C574())
	nox_xxx_wndSetIcon_46AE60(wolWindows.mapPanel, nox_wol_map_icon(region))
	id, line := "JoinServer", int32(382)
	if LobbyHostSelectionActive_69B55C() == 1 {
		id, line = "CreateMsg", 377
	}
	wolSetHeading(wolWindows.heading, wolWindowString(id, line))
	sub_49FDB0(C.int(LobbySelectedRegion_59C574()))
}

//export sub_43B630
func sub_43B630() *C.uint32_t { ShowWOLConnectingDialog_43B630(); return nil }

//export sub_43B6E0
func sub_43B6E0() { notifyWOLKick_43B6E0() }

//export sub_43B750
func sub_43B750() { notifyWOLTimeout_43B750() }

//export nox_gui_wol_gameModeString_43BCB0
func nox_gui_wol_gameModeString_43BCB0(mode C.short) *C.wchar2_t {
	return (*C.wchar2_t)(unsafe.Pointer(wolGameModeLabel(noxflags.GameFlag(uint16(mode)))))
}
