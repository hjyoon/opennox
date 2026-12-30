package legacy

/*
#include "client__gui__guiinv.h"
#include "client__gui__guimsg.h"
#include "GAME2_1.h"

typedef const nox_modifier_attrs_t inventory_const_modifier_attrs_t;
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
)

var (
	_ [unsafe.Sizeof(itemAmountAttributes{})]byte                 = [C.sizeof_nox_modifier_attrs_t]byte{}
	_ [unsafe.Offsetof(itemAmountAttributes{}.packedCharges)]byte = [unsafe.Offsetof(C.nox_modifier_attrs_t{}.field_16)]byte{}
	_ [unsafe.Sizeof(ntype.Point32{})]byte                        = [C.sizeof_int2]byte{}
)

func clientInventoryString(key string, line int32) *wchar2_t {
	return nox_strman_loadString_40F1D0(internCStr(key), nil, internCStr(`C:\NoxPost\src\Client\Gui\guiinv.c`), line)
}

//export nox_xxx_spritePickup_461660
func nox_xxx_spritePickup_461660(code, thingType C.int, attrs *C.inventory_const_modifier_attrs_t) C.int {
	return C.int(bool2int(pickupInventoryItem(uint32(code), uint32(thingType), (*itemAmountAttributes)(unsafe.Pointer(attrs)))))
}

//export sub_4617C0
func sub_4617C0(code, thingType C.int, attrs *C.inventory_const_modifier_attrs_t, pos *C.int2) C.int {
	return C.int(bool2int(insertNewInventoryPickup_4617C0(uint32(code), uint32(thingType),
		(*itemAmountAttributes)(unsafe.Pointer(attrs)), (*ntype.Point32)(unsafe.Pointer(pos)))))
}

//export sub_461A80
func sub_461A80(code C.int) {
	removeDroppedInventoryItem_461A80(uint32(code))
}

//export sub_462040
func sub_462040(code C.int) {
	applyInventoryEquipReport_462040(uint32(code))
}

//export nox_xxx_cliInventorySpriteUpd_465A30
func nox_xxx_cliInventorySpriteUpd_465A30() { updateInventoryDragSprite() }
