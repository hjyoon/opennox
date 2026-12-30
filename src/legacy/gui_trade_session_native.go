package legacy

/*
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME3_1.h"
#include "client__gui__window.h"
#include "noxstring.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_xxx_func_4C0610
func nox_xxx_func_4C0610() C.int { return C.int(tradeActionPacket(tradeCancelRequest)) }

//export nox_xxx_clientTrade_4C0CE0
func nox_xxx_clientTrade_4C0CE0() C.int { return C.int(tradeActionPacket(tradeAcceptRequest)) }

//export nox_xxx_clientTrade_0_4C08E0
func nox_xxx_clientTrade_0_4C08E0(drawable *nox_drawable) C.int {
	return C.int(sendTradeItemRemoval_4C08E0(asDrawable(drawable)))
}

//export sub_4C0630
func sub_4C0630(win *nox_window, event C.int, packed, unused C.uintptr_t) C.int {
	return C.int(handleTradePointer_4C0630(int(event), tradePackedPoint(uintptr(packed))))
}

//export sub_4C0C90
func sub_4C0C90(win *nox_window, event C.int, arg, unused C.uintptr_t) C.int {
	return C.int(handleTradeButton_4C0C90(int(event), AsWindowP(alloc.PointerFromNativeWord(uintptr(arg)))))
}

//export nox_xxx_closeP2PTradeWnd_4C12A0
func nox_xxx_closeP2PTradeWnd_4C12A0() C.int {
	Nox_xxx_closeP2PTradeWnd_4C12A0()
	return 0
}

//export nox_xxx_showP2PTradeWnd_4C12D0
func nox_xxx_showP2PTradeWnd_4C12D0() C.int { return C.int(showClientTrade_4C12D0()) }

//export nox_xxx_netP2PStartTrade_4C1320
func nox_xxx_netP2PStartTrade_4C1320(data *C.nox_trade_const_u8_t) C.int {
	return C.int(startClientTrade_4C1320(unsafe.Pointer(data)))
}

//export sub_4C1410
func sub_4C1410() C.int { return C.int(resetClientTradeContents_4C1410()) }

//export sub_4C1590
func sub_4C1590() C.int { return C.int(finishClientTrade_4C1590()) }

//export nox_xxx_prepareP2PTrade_4C1BF0
func nox_xxx_prepareP2PTrade_4C1BF0() C.int { return C.int(prepareClientTrade_4C1BF0()) }
