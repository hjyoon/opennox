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
	_ [unsafe.Sizeof(itemAmountAttributes{})]byte         = [C.sizeof_nox_modifier_attrs_t]byte{}
	_ [unsafe.Offsetof(itemAmountAttributes{}.field)]byte = [unsafe.Offsetof(C.nox_modifier_attrs_t{}.field_16)]byte{}
	_ [unsafe.Sizeof(ntype.Point32{})]byte                = [C.sizeof_int2]byte{}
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
	return C.int(bool2int(insertNewInventoryItem(uint32(code), uint32(thingType),
		(*itemAmountAttributes)(unsafe.Pointer(attrs)), (*ntype.Point32)(unsafe.Pointer(pos)))))
}

//export sub_461A80
func sub_461A80(code C.int) {
	if cell, index := inventoryLookupNativeSearch(uint32(code)); cell != nil {
		refresh := cell.field_0 != nil && cell.field_0.flags28&0x10 != 0
		sub_461E60(cell, C.uint32_t(index))
		cell.field_132 = 0
		sub_461B50()
		if drawable := sub_461F90(code); drawable != nil {
			nox_xxx_spriteDelete_45A4B0(drawable)
		}
		if refresh {
			sub_472310()
		}
		return
	}
	dragged := nox_client_inventory_get_dragged()
	if dragged == nil || dragged.field_32 != C.uint32_t(code) {
		nox_xxx_printCentered_445490(clientInventoryString("DroppedNotFound", 1439))
		return
	}
	if dragged.flags28&0x10 != 0 {
		sub_472310()
	}
	nox_xxx_spriteDelete_45A4B0(dragged)
	nox_client_inventory_set_dragged(nil)
	legacyWords.dword_5d4594_1049856 = 0
	nox_xxx_cursorResetDraggedItem_4776A0()
}

func clientInventoryCloneDrawable(source *nox_drawable) *nox_drawable {
	return (*nox_drawable)(cloneInventoryDrawable(asDrawable(source)).C())
}

//export sub_462040
func sub_462040(code C.int) {
	cell, _ := inventoryLookupNativeSearch(uint32(code))
	var source *nox_drawable
	if cell != nil {
		source = cell.field_0
	} else {
		source = nox_client_inventory_get_dragged()
	}
	// The stack owns an item's net code until the sprite is being dragged.
	if source == nil || cell == nil && source.field_32 != C.uint32_t(code) {
		nox_xxx_printCentered_445490(clientInventoryString("EquippedNotFound", 1605))
		return
	}
	slot := sub_4622E0(source)
	if slot == 9 {
		nox_xxx_printCentered_445490(clientInventoryString("TooManyEquipped", 1701))
		return
	}
	equipped := clientInventoryCloneDrawable(source)
	if equipped == nil {
		nox_xxx_printCentered_445490(clientInventoryString("DrawablesExhausted", 1619))
		return
	}
	equipped.field_32 = C.uint32_t(code)
	sub_4623E0(equipped, slot)
	if cell != nil {
		cell.field_132 = 1
		if cell.field_136 != 0 {
			nox_xxx_clientSetAltWeapon_461550(nil)
			cell.field_136 = 0
		}
	}
	if equipped.flags28&0x1000000 != 0 && equipped.flags29&0xc != 0 {
		clientInventoryEquipAmmo()
	}
	if slot == 0 {
		clientItemStorage.equipped_item_code = equipped.field_32
	}
	if item := drawableItemData(equipped); item.Field_112_0 >= 0 {
		sub_470D90(C.int(item.Field_112_0), C.int(item.Field_112_2))
	}
	if code := legacyWords.dword_5d4594_1062496; code != 0 {
		if alternate, _ := inventoryLookupNativeSearch(uint32(code)); alternate != nil {
			alternate.field_136 = 1
			nox_xxx_clientSetAltWeapon_461550(alternate)
			legacyWords.dword_5d4594_1062496 = 0
		}
	}
}

func clientInventoryEquipAmmo() {
	if code := clientItemStorage.equipped_item_code; code != 0 {
		if cell, _ := inventoryLookupNativeSearch(uint32(code)); cell != nil && cell.field_0 != nil {
			cell.field_0.field_32 = cell.field_4
			nox_xxx_clientEquip_4623B0(cell.field_0)
			return
		}
	}
	for row := range inventoryRows - 1 {
		for column := range inventoryColumns {
			cell := inventoryGridCell(row, column)
			drawable := cell.field_0
			if cell.field_140 != 0 && drawable != nil && drawable.flags28&0x1000000 != 0 && drawable.flags29 == 2 {
				drawable.field_32 = cell.field_4
				nox_xxx_clientEquip_4623B0(drawable)
				return
			}
		}
	}
}

//export nox_xxx_cliInventorySpriteUpd_465A30
func nox_xxx_cliInventorySpriteUpd_465A30() {
	cell := inventoryGridCell(int(legacyWords.dword_5d4594_1049800_inventory_click_row_index), int(legacyWords.dword_5d4594_1049796_inventory_click_column_index))
	if cell.field_140 == 0 {
		return
	}
	dragged := clientInventoryCloneDrawable(cell.field_0)
	nox_client_inventory_set_dragged(dragged)
	if dragged == nil {
		nox_xxx_printCentered_445490(clientInventoryString("DrawablesExhausted", 1123))
		return
	}
	dragged.field_32 = cell.field_4
	sub_461E60(cell, 0)
}
