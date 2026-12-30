package legacy

/*
#include "cgo_const.h"
#include "GAME1_2.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
#include "client__gui__window.h"
#include "common__strman.h"
*/
import "C"

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

type summonNativeWindows struct {
	root, grid, button, popup *nox_window
}

var summonWindows = (*summonNativeWindows)(unsafe.Pointer(&summonWindowOwner))

//export sub_4C1CA0
func sub_4C1CA0(command C.int) C.int {
	return C.int(setSummonCommand_4C1CA0(int32(command)))
}

//export nox_xxx_guiSummonCreatureLoad_4C1D80
func nox_xxx_guiSummonCreatureLoad_4C1D80() C.int {
	return C.int(Nox_xxx_guiSummonCreatureLoad_4C1D80())
}

//export nox_xxx_guiDrawSummonBox_4C1FE0
func nox_xxx_guiDrawSummonBox_4C1FE0(win *nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawSummonCage_4C1FE0(asWindow(win), asWindowData(draw)))
}

//export nox_xxx_guiDrawSummon_4C2440
func nox_xxx_guiDrawSummon_4C2440(thing C.int) *nox_video_bag_image_t {
	return (*nox_video_bag_image_t)(summonCageImage(int32(thing)).C())
}

//export nox_xxx_guiHideSummonWindow_4C2470
func nox_xxx_guiHideSummonWindow_4C2470() C.int {
	return C.int(hideSummonPopup_4C2470())
}

//export sub_4C24A0
func sub_4C24A0(win *nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawBlankSummonWindow_4C24A0(asWindow(win), asWindowData(draw)))
}

//export nox_xxx_wndSummonBigButtonProc_4C24B0
func nox_xxx_wndSummonBigButtonProc_4C24B0(win *nox_window, event C.int, packed, unused C.uintptr_t) C.int {
	return C.int(handleSummonOrderButton_4C24B0(int(event), uintptr(packed)))
}

//export nox_xxx_wndSummonCreateList_4C2560
func nox_xxx_wndSummonCreateList_4C2560(pos *C.int2) {
	openSummonCommandPopup_4C2560(image.Pt(int(pos.field_0), int(pos.field_4)))
}

//export sub_4C2A00
func sub_4C2A00(x, y, color, shadow C.int, text *C.short) C.int {
	return C.int(drawSummonOutlinedText_4C2A00(int32(x), int32(y), uint32(color), uint32(shadow), (*uint16)(unsafe.Pointer(text))))
}

//export sub_4C27F0
func sub_4C27F0(win *nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawSummonCommand_4C27F0(asWindow(win), asWindowData(draw)))
}

//export nox_client_orderCreature
func nox_client_orderCreature(creature *C.nox_gui_summon_record, command C.int) {
	sendSummonOrder_4C2A84(asSummonRecord(unsafe.Pointer(creature)), int32(command))
}

//export nox_xxx_clientOrderCreature_4C2A60
func nox_xxx_clientOrderCreature_4C2A60(win *nox_window, event C.int, a, b C.uintptr_t) C.int {
	return C.int(handleSummonCommand_4C2A60(asWindow(win), int(event)))
}

//export nox_xxx_wndSummonProc_4C2B10
func nox_xxx_wndSummonProc_4C2B10(win *nox_window, event C.int, packed, unused C.uintptr_t) C.int {
	return C.int(handleSummonGrid_4C2B10(asWindow(win), int(event), uintptr(packed)))
}

//export sub_4C2BD0
func sub_4C2BD0(win *nox_window, event C.int, a, b C.uintptr_t) C.int {
	return C.int(gui.EventRespInt(ignoreSummonControlRootInput_4C2BD0(asWindow(win), nil)))
}

//export sub_4C2BE0
func sub_4C2BE0(win *nox_window, event C.int, a, b C.uintptr_t) C.int {
	return C.int(gui.EventRespInt(consumeSummonControlInput_4C2BE0(asWindow(win), nil)))
}

//export sub_4C2C20
func sub_4C2C20(win *nox_window, draw *C.nox_window_data, packed C.uintptr_t) C.int {
	summonGridTooltip_4C2C20(asWindow(win), asWindowData(draw), uintptr(packed))
	return 1
}

//export sub_4C2C60
func sub_4C2C60(win *nox_window, pos *C.nox_summon_const_position_t) *wchar2_t {
	return (*wchar2_t)(unsafe.Pointer(summonTooltipText_4C2C60(asWindow(win), image.Pt(int(pos.field_0), int(pos.field_4)))))
}

//export sub_4C2CE0
func sub_4C2CE0(win *nox_window, draw *C.nox_window_data, packed C.uintptr_t) C.int {
	summonOrderTooltip_4C2CE0(asWindow(win), asWindowData(draw), uintptr(packed))
	return 1
}

func init() {
	summonWindowABIHandlers = [summonCallbackGroupCount]summonWindowCallbacks{
		summonCageRootCallbacks:    {C.sub_4C2BD0, C.sub_4C24A0, nil},
		summonGridCallbacks:        {C.nox_xxx_wndSummonProc_4C2B10, C.nox_xxx_guiDrawSummonBox_4C1FE0, C.sub_4C2C20},
		summonCageFrameCallbacks:   {C.sub_4C2BE0, C.sub_4C24A0, nil},
		summonOrderButtonCallbacks: {C.nox_xxx_wndSummonBigButtonProc_4C24B0, nil, C.sub_4C2CE0},
		summonPopupFrameCallbacks:  {nil, C.sub_4C26F0, nil},
		summonPopupRowCallbacks:    {C.nox_xxx_clientOrderCreature_4C2A60, C.sub_4C27F0, nil},
	}
}
