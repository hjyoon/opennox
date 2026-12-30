package legacy

/*
#include "GAME2_2.h"
#include "client__gui__window.h"

typedef const uint8_t nox_shop_modifier_id_t;
typedef const uint32_t nox_shop_position_word_t;

*/
import "C"

import (
	"unsafe"
)

type shopInventoryCell = C.nox_shop_inventory_cell_t

var shopInventory = (*C.nox_shop_inventory_t)(unsafe.Pointer(shopInventoryRuntime))

var (
	_ [C.sizeof_nox_shop_inventory_cell_t]byte             = [unsafe.Sizeof(shopStockCell{})]byte{}
	_ [C.sizeof_nox_shop_inventory_t]byte                  = [unsafe.Sizeof(*shopInventoryRuntime)]byte{}
	_ [unsafe.Offsetof(shopInventoryCell{}.count)]byte     = [unsafe.Offsetof(shopStockCell{}.count)]byte{}
	_ [unsafe.Offsetof(shopInventoryCell{}.net_codes)]byte = [unsafe.Offsetof(shopStockCell{}.netCodes)]byte{}
	_ [unsafe.Offsetof(shopInventoryCell{}.price)]byte     = [unsafe.Offsetof(shopStockCell{}.price)]byte{}
)

//export nox_client_shop_inventory_storage
func nox_client_shop_inventory_storage() *C.nox_shop_inventory_t {
	return shopInventory
}

func shopRoot() *nox_window { return (*nox_window)(shopWindow.C()) }

func shopCell(row, col int) *shopInventoryCell {
	return &shopInventory[row+shopRows*col]
}

//export sub_478080
func sub_478080(code C.uint32_t) *nox_drawable {
	if cell := activeShopStock(uint32(code)); cell != nil {
		return (*shopInventoryCell)(unsafe.Pointer(cell)).drawable
	}
	return nil
}

//export sub_4780A0
func sub_4780A0(code C.uint32_t) *shopInventoryCell {
	return (*shopInventoryCell)(unsafe.Pointer(findShopStockCellByNetCode_4780A0(uint32(code))))
}

//export sub_478F10
func sub_478F10() { resetShopStock_478F10() }

//export nox_gui_shop_state
func nox_gui_shop_state(mode, count *C.uint32_t) C.int {
	active, currentMode, itemCount := Nox_gui_shopState()
	if mode != nil {
		*mode = C.uint32_t(currentMode)
	}
	if count != nil {
		*count = C.uint32_t(itemCount)
	}
	return C.int(bool2int(active))
}

//export sub_478F80
func sub_478F80() C.int { DestroyShopWindow_478F80(); return 0 }

//export nox_xxx_getShopPic_4790F0
func nox_xxx_getShopPic_4790F0(typeID C.int) *nox_video_bag_image_t {
	return (*nox_video_bag_image_t)(loadShopPortrait(int32(typeID)).C())
}

//export sub_479280
func sub_479280() { CloseShopWindow_479280() }

//export sub_479300
func sub_479300(typeID, code, price C.uint32_t, durability C.uint16_t, modifiers *C.nox_shop_modifier_id_t) C.uint32_t {
	return C.uint32_t(addShopStock_479300(uint32(typeID), uint32(code), uint32(price), uint16(durability), (*[4]byte)(unsafe.Pointer(modifiers))))
}

//export sub_4793C0
func sub_4793C0(typeID C.uint32_t) *shopInventoryCell {
	return (*shopInventoryCell)(unsafe.Pointer(findCompatibleShopStockCell_4793C0(uint32(typeID))))
}

//export sub_479430
func sub_479430() *shopInventoryCell {
	return (*shopInventoryCell)(unsafe.Pointer(findEmptyShopStockCell_479430()))
}

//export sub_479480
func sub_479480(code C.uint32_t) C.uint32_t { return C.uint32_t(removeShopStock_479480(uint32(code))) }

//export sub_4794D0
func sub_4794D0(cell *shopInventoryCell, code C.uint32_t) C.int {
	return C.int(removeShopStockCode_4794D0((*shopStockCell)(unsafe.Pointer(cell)), uint32(code)))
}

//export sub_4795A0
func sub_4795A0(mode C.int) { setShopMode_4795A0(int32(mode)) }

//export sub_479880
func sub_479880(point *C.uint32_t) C.bool {
	return C.bool(nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(point)), (*C.int4)(g2ServerMem(1098380))) != 0)
}

func shopCellAt(point *C.int2) *shopInventoryCell {
	col := (uint32(point.field_0) - *g2ServerWord(1098380)) / 50
	row := (uint32(point.field_4) - *g2ServerWord(1098384) + uint32(clientItemStorage.shop_scroll)) / 50
	return shopCell(int(min(row, shopRows-1)), int(min(col, shopCols-1)))
}

//export sub_4798A0
func sub_4798A0(point *C.nox_shop_position_word_t) *nox_drawable {
	if !sub_479880((*C.uint32_t)(unsafe.Pointer(point))) {
		return nil
	}
	cell := shopCellAt((*C.int2)(unsafe.Pointer(point)))
	if cell.count == 0 {
		return nil
	}
	cell.drawable.field_32 = cell.net_codes[0]
	return cell.drawable
}
