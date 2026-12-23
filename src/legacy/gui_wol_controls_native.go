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
	mouse := nox_client_getMousePos_4309F0()
	popup := wolWindows.serverInfo
	if popup != nil && wndIsShown_nox_xxx_wndIsShown_46ACC0(popup) == 0 && LobbyJoinPending_69B558() == 0 {
		w := asWindow(popup)
		margin := image.Pt(32, 32)
		origin := w.GlobalPos()
		lo := origin.Sub(margin)
		hi := origin.Add(w.Size()).Add(margin)
		x, y := int(mouse.x), int(mouse.y)
		if x < lo.X || x > hi.X || y < lo.Y || y > hi.Y {
			nox_window_set_hidden(wolWindows.serverInfo, 1)
			nox_window_call_field_94_fnc(wolWindows.gameList, 16403, ^uintptr(0), 0, nil, 0)
			SetLobbyServerInfoOpen_69B564(0)
			nox_xxx_wnd_46C6E0(wolWindows.serverInfo)
			nox_xxx_windowFocus_46B500(wolWindows.root)
		}
	}
	if sub_4A28B0() != 0 && !bool(nox_xxx_wndPointInWnd_46AAB0((*nox_window)(nearbyWOLPopup_7139D8.C()), mouse.x, mouse.y)) {
		sub_4A2890()
		nox_xxx_windowFocus_46B500(wolWindows.root)
	}
	if LobbyHostSelectionActive_69B55C() != 0 && sub_438DD0(C.uint(mouse.x), C.uint(mouse.y)) != 0 {
		C.nox_client_setCursorType_477610(9)
	} else if C.sub_44A4A0() == 0 {
		C.nox_client_setCursorType_477610(0)
	}
	return 1
}

//export sub_438DD0
func sub_438DD0(x, y C.uint) C.int {
	if LobbySelectedRegion_59C574() == -1 {
		return C.int(bool2int(x > 216 && x < 600 && y > 27 && y < 451))
	}
	return C.int(bool2int(x > 226 && x < 590 && y > 37 && y < 441))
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
