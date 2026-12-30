package legacy

/*
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2_2.h"
#include "client__gui__window.h"
#include "client__shell__noxworld.h"

*/
import "C"

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

//export sub_438C80
func sub_438C80(win *nox_window, draw *C.nox_window_data) C.int {
	return C.int(handleNoxWorldPopupPointer_438C80())
}

func handleNoxWorldPopupPointer_438C80() int32 {
	mouse := nox_client_getMousePos_4309F0()
	if LobbyServerInfoPointerOutside(wolWindowStorage.serverInfo, image.Pt(int(mouse.x), int(mouse.y))) {
		nox_window_set_hidden(wolWindows.serverInfo, 1)
		nox_window_call_field_94_fnc(wolWindows.gameList, 16403, ^uintptr(0), 0, nil, 0)
		SetLobbyServerInfoOpen_69B564(0)
		nox_xxx_wnd_46C6E0(wolWindows.serverInfo)
		nox_xxx_windowFocus_46B500(wolWindows.root)
	}
	if nearbyWOLServersOpen_4A28B0() && !bool(nox_xxx_wndPointInWnd_46AAB0((*nox_window)(nearbyWOLPopup_7139D8.C()), mouse.x, mouse.y)) {
		closeNearbyWOLServers_4A2890()
		nox_xxx_windowFocus_46B500(wolWindows.root)
	}
	if LobbyHostSelectionActive_69B55C() != 0 && lobbyMapPanelContainsPoint_438DD0(uint32(mouse.x), uint32(mouse.y)) {
		GetClient().Nox_client_setCursorType(gui.CursorCreateGame)
	} else if HasModalDialog_44A4A0() == 0 {
		GetClient().Nox_client_setCursorType(gui.CursorSelect)
	}
	return 1
}

//export sub_438DD0
func sub_438DD0(x, y C.uint) C.int {
	return C.int(bool2int(lobbyMapPanelContainsPoint_438DD0(uint32(x), uint32(y))))
}

func wolGameColumnsSend(event int32, eventData, eventValue uintptr) {
	for _, column := range wolWindows.gameColumns {
		nox_window_call_field_94_fnc(column, event, eventData, eventValue, nil, 0)
	}
}

//export sub_438EF0
func sub_438EF0(win *nox_window, event C.int, eventData, eventValue C.uintptr_t) C.int {
	if event != 19 && event != 20 {
		return nox_xxx_wndListboxProcWithoutData10_4A28E0(win, event, eventData, eventValue)
	}
	data := game3ListData(win)
	if data == nil {
		return 0
	}
	control := &data.ScrollUpButton
	if event == 20 {
		control = &data.ScrollDownButton
	}
	nox_window_call_field_94_fnc(wolWindows.gameList, gui.EventControlActivated, uintptr(*control), 0, nil, 0)
	for i := range wolWindows.gameColumns {
		nox_window_call_field_94_fnc(wolWindows.gameColumns[i], gui.EventControlActivated, uintptr(*control), 0, nil, 0)
	}
	return 0
}

//export sub_439050
func sub_439050(win *nox_window, event C.uint, eventData, eventValue C.uintptr_t) C.int {
	switch event {
	case 23:
		return 1
	case 0x4000:
		sender := (*nox_window)(unsafe.Pointer(uintptr(eventData)))
		list := wolWindows.gameList
		if sender == nox_xxx_wndGetChildByID_46B0C0(list, 10043) ||
			sender == nox_xxx_wndGetChildByID_46B0C0(list, 10044) {
			wolGameColumnsSend(0x4000, uintptr(eventData), 0)
		}
	case 0x4009:
		nox_xxx_wndListboxProcPre_4A30D0(win, event, eventData, eventValue)
		wolGameColumnsSend(16412, uintptr(gui.FirstVisibleListRow_4A4800(game3ListData(win))), 0)
	case 0x400e, 0x400f:
		wolGameColumnsSend(int32(event), uintptr(eventData), uintptr(eventValue))
	case 16400:
		id := nox_xxx_wndGetID_46B0A0((*nox_window)(unsafe.Pointer(uintptr(eventData))))
		if id >= 10038 && id <= 10042 {
			wolGameColumnsSend(16403, uintptr(eventValue), 0)
			if uintptr(eventValue) < uintptr(LobbyServerResultCount_69B584()) {
				pos := nox_client_getMousePos_4309F0()
				record := sub_4A04C0(C.int(eventValue))
				SetSelectedLobbyServer_69B3B4((*Nox_gui_server_ent_t)(unsafe.Pointer(record)))
				C.nox_client_gui_serverInfoBlockCheckExp_439370((*C.int2)(unsafe.Pointer(&pos)), record)
			}
		}
	case 16403, 16412:
		wolGameColumnsSend(int32(event), uintptr(eventData), 0)
	}
	return C.int(nox_xxx_wndListboxProcPre_4A30D0(win, event, eventData, eventValue))
}

//export sub_439450
func sub_439450(x, y C.int, dst *C.uint32_t) *C.uint32_t {
	if dst == nil {
		return nil
	}
	p := WOLServerInfoPosition_439450(image.Pt(int(x), int(y)), LobbyListMode_59C570() == 1)
	out := unsafe.Slice(dst, 2)
	out[0], out[1] = C.uint32_t(p.X), C.uint32_t(p.Y)
	return dst
}
