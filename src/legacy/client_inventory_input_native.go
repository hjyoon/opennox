package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guiinv.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/ntype"
)

func init() { inventoryDropAction.identity = unsafe.Pointer(C.sub_465CD0) }

//export nox_xxx_XorEaxEaxSub_464BA0
func nox_xxx_XorEaxEaxSub_464BA0(win *C.nox_window, event C.int, a, b C.uintptr_t) C.int { return 0 }

//export nox_xxx_inventoryWndProc_464BB0
func nox_xxx_inventoryWndProc_464BB0(win *C.nox_window, event C.int, a, b C.uintptr_t) C.int {
	return C.int(handleInventoryFramePointer_464BB0(int(event)))
}

//export sub_464770
func sub_464770(win *C.nox_window, event C.int, packed, unused C.uintptr_t) C.int {
	return C.int(handleInventoryAlternatePointer_464770(int(event), uintptr(packed)))
}

//export nox_xxx_trade_4657B0
func nox_xxx_trade_4657B0(code C.short) C.int {
	return C.int(sendShopItemPacket(30, uint16(code)))
}

//export nox_xxx_clientTrade_465870
func nox_xxx_clientTrade_465870(code C.short) C.int {
	return C.int(sendShopItemPacket(28, uint16(code)))
}

//export nox_xxx_clientTradeMB_4657E0
func nox_xxx_clientTradeMB_4657E0(point *C.uint32_t) C.char {
	return C.char(requestInventoryShopSell((*ntype.Point32)(unsafe.Pointer(point))))
}

//export sub_4658A0
func sub_4658A0(win *C.nox_window, point *C.int2) {
	beginInventoryPointerDrag_4658A0((*ntype.Point32)(unsafe.Pointer(point)))
}

//export nox_xxx_clientDrop_465BE0
func nox_xxx_clientDrop_465BE0(position *C.int2) C.int {
	return C.int(dropDraggedInventoryItem(inventoryImagePoint((*ntype.Point32)(unsafe.Pointer(position)))))
}

//export nox_xxx_clientKeyEquip_465C30
func nox_xxx_clientKeyEquip_465C30(column, row C.int) C.int {
	return C.int(bool2int(keyEquipInventoryItem(int32(column), int32(row))))
}

//export nox_xxx_clientUse_465C70
func nox_xxx_clientUse_465C70(drawable *C.nox_drawable) {
	if drawable != nil {
		sendInventoryItem(netmsg.MSG_TRY_USE, asDrawable(drawable))
	}
}

//export sub_465CA0
func sub_465CA0() C.int { return C.int(openInventoryIdentify_465CA0()) }

//export sub_465CD0
func sub_465CD0(position *C.int2, code, thingType, amount, extra C.uint32_t) {
	acceptInventoryDrop_465CD0((*ntype.Point32)(unsafe.Pointer(position)), uint32(code), uint32(thingType), uint32(amount), uint32(extra))
}
