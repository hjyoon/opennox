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

func shopString(key string, line int32) *wchar2_t {
	return nox_strman_loadString_40F1D0(internCStr(key), nil, internCStr(shopSource), line)
}

func shopItemAttrs(dr *nox_drawable) *C.nox_item_amount_const_attrs_t {
	if dr.flags28&0x13001000 != 0 {
		return (*C.nox_item_amount_const_attrs_t)(unsafe.Pointer(drawableItemData(dr)))
	}
	return nil
}

//export sub_478730
func sub_478730(point *C.int) { openShopBuy(*(*ntype.Point32)(unsafe.Pointer(point))) }

func drawShopInstructions(pos *C.int2, text **uint16, key string, line int32, white bool) C.int {
	inventory := asWindow(nox_xxx_wndGetChildByID_46B0C0(shopRoot(), 3806))
	origin, size := inventory.GlobalPos(), inventory.Size()
	if white {
		nox_xxx_drawSetTextColor_434390(int32(renderPalette.white))
	}
	nox_client_drawImageAt_47D2C0(shopBorderImage, int32(pos.field_0), int32(pos.field_4))
	if *text == nil && key != "" {
		*text = (*uint16)(unsafe.Pointer(shopString(key, line)))
	}
	if *text == nil {
		return 0
	}
	return C.int(nox_xxx_drawStringWrap_43FAF0(nil, (*wchar2_t)(unsafe.Pointer(*text)), int32(origin.X)+8, int32(origin.Y)+8,
		int32(size.X)-16, int32(size.Y)-16))
}

//export sub_478A70
func sub_478A70(pos *C.int2) C.int {
	return drawShopInstructions(pos, &shopDialogText.buy, "", 0, true)
}

//export sub_478B10
func sub_478B10(pos *C.int2) *wchar2_t {
	drawShopInstructions(pos, &shopDialogText.sell, "SellInstructions", 597, false)
	return (*wchar2_t)(unsafe.Pointer(shopDialogText.sell))
}

//export sub_478BC0
func sub_478BC0(pos *C.int) *wchar2_t {
	drawShopInstructions((*C.int2)(unsafe.Pointer(pos)), &shopDialogText.repair, "RepairInstructions", 628, true)
	return (*wchar2_t)(unsafe.Pointer(shopDialogText.repair))
}

//export nox_xxx_cliStartShopDlg_478FD0
func nox_xxx_cliStartShopDlg_478FD0(name *C.nox_shop_const_wchar2_t, intro *C.char, typeID C.int) C.int {
	return C.int(openClientShop((*uint16)(unsafe.Pointer(name)), GoString(intro), int32(typeID)))
}

//export sub_479520
func sub_479520(amount C.int) { showShopInsufficientGold(int32(amount)) }

//export sub_4795E0
func sub_4795E0(code, price C.int) C.int {
	return C.int(openShopSell(uint32(code), int32(price)))
}

//export sub_479740
func sub_479740(code C.int, price C.uint) { openShopRepair(uint32(code), uint32(price)) }
