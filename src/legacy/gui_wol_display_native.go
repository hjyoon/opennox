package legacy

/*
#include "GAME1_2.h"
#include "client__gui__window.h"
#include "client__shell__noxworld.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/flags"
)

//export sub_437320
func sub_437320(record *C.nox_gui_server_ent_t) C.int {
	return C.int(updateWOLMapRowIcon_437320((*Nox_gui_server_ent_t)(unsafe.Pointer(record))))
}

//export sub_4375C0
func sub_4375C0(enabled C.int) { SetLobbyMapMarkersEnabled_4375C0(int(enabled)) }

//export sub_437860
func sub_437860(x, y C.int) C.int { return C.int(LobbyMapRegionAt_437860(int(x), int(y))) }

//export sub_4379C0
func sub_4379C0() { ClearLobbyServerListRows_4379C0() }

//export sub_438330
func sub_438330() C.int {
	return C.int(finishNoxWorldSlideOut_438330())
}

func finishNoxWorldSlideOut_438330() int32 {
	anim := asGUIAnim(legacyPointers.wolWindowAnimation)
	callback := anim.AfterSlideOutCallback
	anim.Free()
	if !noxflags.HasGame(noxflags.GameSessionLoopActive) {
		CloseLobbyBrowser_43A9D0()
	}
	if callback != nil {
		gui.CallAnimationProc(callback)
	}
	return 1
}

//export sub_438370
func sub_438370() C.int {
	anim := asGUIAnim(legacyPointers.wolWindowAnimation)
	if anim.State() == gui.AnimOutDone {
		return C.int(finishNoxWorldSlideOut_438330())
	}
	anim.SetState(gui.AnimOut)
	sub_43BE40(int32(gui.AnimOut))
	nox_xxx_clientPlaySoundSpecial_452D80(923, 100)
	return 1
}

//export sub_438480
func sub_438480() C.int {
	list, info := wolWindows.gameList, wolWindows.serverDetails
	if list == nil || info == nil {
		return 0
	}
	gameData := (*gui.ScrollListBoxData)(asWindow(list).WidgetData)
	infoData := (*gui.ScrollListBoxData)(asWindow(info).WidgetData)
	if gameData == nil || infoData == nil {
		return 0
	}
	columns := wolWindows.gameColumns
	nox_xxx_wndSetProc_46B2C0(list, C.sub_439050)
	nox_xxx_wndSetWindowProc_46B300(list, C.sub_438EF0)
	for _, column := range columns {
		sub_46B120(column, list)
		nox_xxx_wndSetWindowProc_46B300(column, C.sub_438EF0)
	}
	nox_xxx_wndSetID_46B080((*nox_window)(infoData.ScrollUpButton), 10035)
	nox_xxx_wndSetID_46B080((*nox_window)(infoData.ScrollDownButton), 10036)
	nox_xxx_wndSetID_46B080((*nox_window)(infoData.ScrollSlider), 10032)
	var result C.int
	for i, control := range [...]unsafe.Pointer{gameData.ScrollUpButton, gameData.ScrollDownButton, gameData.ScrollSlider} {
		for _, column := range columns {
			result = C.int(nox_window_call_field_94_fnc(column, int32(16408+i), uintptr(control), 0, nil, 0))
		}
	}
	return result
}
