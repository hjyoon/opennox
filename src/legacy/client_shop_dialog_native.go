package legacy

/*
#include "GAME1_3.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME3_1.h"
#include "client__gui__guishop.h"
#include "noxstring.h"

typedef const wchar2_t nox_shop_const_wchar2_t;
*/
import "C"

import (
	"github.com/opennox/opennox/v1/common/ntype"
	"unsafe"
)

func init() {
	shopBuyAction.identity = unsafe.Pointer(C.sub_478850)
	shopSellAction.identity = unsafe.Pointer(C.sub_479690)
	shopCancelSellAction.identity = unsafe.Pointer(C.sub_479680)
	shopRepairAction.identity = unsafe.Pointer(C.sub_479820)
	shopCancelRepairAction.identity = unsafe.Pointer(C.sub_479810)
}

//export sub_478730
func sub_478730(point *C.int) {
	openShopBuyAmountDialog_478730(*(*ntype.Point32)(unsafe.Pointer(point)))
}

//export sub_478A70
func sub_478A70(pos *C.int2) C.int {
	return C.int(drawShopInstructions(int32(pos.field_0), int32(pos.field_4), &shopDialogText.buy, "", true))
}

//export sub_478B10
func sub_478B10(pos *C.int2) *wchar2_t {
	drawShopInstructions(int32(pos.field_0), int32(pos.field_4), &shopDialogText.sell, "SellInstructions", false)
	return (*wchar2_t)(unsafe.Pointer(shopDialogText.sell))
}

//export sub_478BC0
func sub_478BC0(pos *C.int) *wchar2_t {
	point := (*ntype.Point32)(unsafe.Pointer(pos))
	drawShopInstructions(point.X, point.Y, &shopDialogText.repair, "RepairInstructions", true)
	return (*wchar2_t)(unsafe.Pointer(shopDialogText.repair))
}

//export nox_xxx_cliStartShopDlg_478FD0
func nox_xxx_cliStartShopDlg_478FD0(name *C.nox_shop_const_wchar2_t, intro *C.char, typeID C.int) C.int {
	return C.int(openClientShop_478FD0((*uint16)(unsafe.Pointer(name)), GoString(intro), int32(typeID)))
}

//export sub_479520
func sub_479520(amount C.int) { showShopInsufficientGold_479520(int32(amount)) }

//export sub_4795E0
func sub_4795E0(code, price C.int) C.int {
	return C.int(openShopSellAmountDialog_4795E0(uint32(code), int32(price)))
}

//export sub_479740
func sub_479740(code C.int, price C.uint) {
	openShopRepairAmountDialog_479740(uint32(code), uint32(price))
}
