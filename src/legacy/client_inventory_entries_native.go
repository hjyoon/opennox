package legacy

/*
#include "GAME2_1.h"
#include "GAME2_3.h"
#include "GAME3_3.h"
#include "client__gui__guiinv.h"
#include "client__gui__window.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func clientInventoryPlayableCell(column, row C.int) *C.nox_inventory_cell_t {
	if column < 0 || row < 0 || int(column) >= inventoryColumns || int(row) >= inventoryRows-1 {
		return nil
	}
	return inventoryGridCell(int(row), int(column))
}

//export sub_4673F0
func sub_4673F0(x, y C.int) C.int {
	*memmap.PtrInt32(0x5D4594, 1062580) = int32(x)
	*memmap.PtrInt32(0x5D4594, 1062584) = int32(y)
	return x
}

//export sub_467410
func sub_467410(value C.int) C.int {
	*memmap.PtrInt32(0x5D4594, inventoryPlayerEnchantmentsOffset_6D7C20) = int32(value)
	return value
}

//export sub_467420
func sub_467420(value C.char) C.char {
	*memmap.PtrUint8(0x5D4594, inventoryItemEnchantmentsOffset_6D7C1C) = byte(value)
	return value
}

//export sub_467430
func sub_467430() C.uchar {
	return C.uchar(ClientItemEnchantments_467430())
}

//export sub_467440
func sub_467440(value C.int) C.int {
	*memmap.PtrInt32(0x5D4594, InventoryExperienceOffset_6D7C24) = int32(value)
	return value
}

//export sub_467450
func sub_467450(value C.int) C.int {
	*memmap.PtrInt32(0x5D4594, inventoryArmorFactorOffset_6D7C28) = int32(value)
	return value
}

//export sub_467470
func sub_467470(index C.int, value C.float) C.int {
	index = C.int(byte(index))
	*memmap.PtrFloat32(0x5D4594, InventoryStatModifiersOffset_6D7E50+4*uintptr(index)) = float32(value)
	return index
}

//export sub_467490
func sub_467490(value C.int) C.int {
	clientUIWords.localPlayerGold_6D7C2C = uint32(value)
	return value
}

//export nox_window_set_visible_unk5
func nox_window_set_visible_unk5(visible C.int) { SetInventoryWeaponHUDVisible_4674B0(int(visible)) }

//export nox_xxx_cliUseCurePoison_4674E0
func nox_xxx_cliUseCurePoison_4674E0(thingType C.int) { useInventoryPotion(int32(thingType)) }

//export nox_xxx_cliInventoryFirstItemByTT_467520
func nox_xxx_cliInventoryFirstItemByTT_467520(thingType C.int) *C.nox_inventory_cell_t {
	return (*C.nox_inventory_cell_t)(unsafe.Pointer(firstInventoryItem(uint32(thingType))))
}

func draggedInventoryItem(code C.int) *nox_drawable {
	return (*nox_drawable)(findDraggedInventoryItem(uint32(code)).C())
}

//export sub_4675E0
func sub_4675E0(code C.int, current, maximum C.short) C.short {
	return C.short(setInventoryItemHealth_4675E0(uint32(code), uint16(current), uint16(maximum)))
}

//export sub_467650
func sub_467650() C.int { return C.int(showInventoryRepair_467650()) }

//export sub_4676D0
func sub_4676D0(code C.int) *C.nox_drawable {
	return (*C.nox_drawable)(findClientInventoryDrawable_4676D0(uint32(code)).C())
}

//export sub_467700
func sub_467700(code C.int) C.int { return C.int(countItemsInInventoryCodeStack_467700(uint32(code))) }

//export sub_467810
func sub_467810(column, row C.int) C.int {
	if cell := clientInventoryPlayableCell(column, row); cell != nil {
		return C.int(cell.field_140)
	}
	return 0
}

//export sub_467850
func sub_467850(thingType C.int) C.int {
	if cell := nox_xxx_cliInventoryFirstItemByTT_467520(thingType); cell != nil {
		return C.int(cell.field_140)
	}
	return 0
}

//export sub_467870
func sub_467870(column, row C.int) *C.char {
	if cell := clientInventoryPlayableCell(column, row); cell != nil {
		return (*C.char)(unsafe.Pointer(&cell.field_4))
	}
	return nil
}

//export sub_4678D0
func sub_4678D0() *C.nox_drawable {
	return (*C.nox_drawable)(inventoryEquippedDurability_4678D0().C())
}

//export sub_467930
func sub_467930(code, current, maximum C.int) *C.nox_drawable {
	return (*C.nox_drawable)(setInventoryItemCharges_467930(uint32(code), int32(current), int32(maximum)).C())
}

//export sub_467B00
func sub_467B00(thingType, incoming C.int) C.int {
	return C.int(checkInventoryItemCapacity_467B00(uint32(thingType), int32(incoming)))
}

//export sub_467BB0
func sub_467BB0() C.int { return C.int(openInventoryTray_467BB0()) }

//export sub_467C10
func sub_467C10() C.int { return C.int(CloseInventoryTray_467C10()) }

//export nox_client_toggleInventory_467C60
func nox_client_toggleInventory_467C60() C.int { return C.int(toggleInventoryTray()) }

//export sub_467C80
func sub_467C80() C.int { return C.int(bool2int(inventoryTrayOpenOrOpening_467C80())) }

//export sub_467CA0
func sub_467CA0() C.int { return C.int(resetInventoryScrollWhenClosed_467CA0()) }
