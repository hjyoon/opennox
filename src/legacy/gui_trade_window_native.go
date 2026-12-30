package legacy

/*
#include "GAME2_2.h"
#include "GAME3_1.h"
#include "client__gui__window.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
)

func init() {
	tradeWindowEventC = unsafe.Pointer(C.sub_4C0C90)
	tradeWindowInputC = unsafe.Pointer(C.sub_4C0630)
	tradeWindowDrawC = unsafe.Pointer(C.sub_4C0D00)
	tradeWindowTooltipC = unsafe.Pointer(C.sub_4C1120)
}

//export sub_4C09D0
func sub_4C09D0() C.int { return C.int(InitializeTradeWindow_4C09D0()) }

//export sub_4C0D00
func sub_4C0D00(win *nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawTradeWindow_4C0D00(asWindow(win), asWindowData(draw)))
}

//export sub_4C0910
func sub_4C0910(pos *C.int2) *tradeClientSlot {
	point := ntype.Point32{X: int32(pos.field_0), Y: int32(pos.field_4)}
	return (*tradeClientSlot)(unsafe.Pointer(tradeLocalOfferAtPoint_4C0910(point)))
}

//export sub_4C11E0
func sub_4C11E0(pos *C.int2) *tradeClientSlot {
	point := ntype.Point32{X: int32(pos.field_0), Y: int32(pos.field_4)}
	return (*tradeClientSlot)(unsafe.Pointer(tradeRemoteOfferAtPoint_4C11E0(point)))
}

//export sub_4C1120
func sub_4C1120(win *nox_window, draw *C.nox_window_data, packed C.int) C.int {
	showTradeOfferTooltip_4C1120(asWindow(win), asWindowData(draw), uintptr(uint32(packed)))
	return 1
}
