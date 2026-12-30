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

	"github.com/opennox/opennox/v1/common/ntype"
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

//export sub_478080
func sub_478080(code C.uint32_t) *nox_drawable {
	return (*nox_drawable)(findActiveShopItemDrawable_478080(uint32(code)).C())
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
	return C.bool(pointInShopStockGrid_479880((*ntype.Point32)(unsafe.Pointer(point))))
}

//export sub_4798A0
func sub_4798A0(point *C.nox_shop_position_word_t) *nox_drawable {
	item, _ := findShopItemDrawableAtPoint_4798A0((*ntype.Point32)(unsafe.Pointer(point)))
	return (*nox_drawable)(item.C())
}
