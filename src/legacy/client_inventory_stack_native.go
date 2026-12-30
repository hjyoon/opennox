package legacy

/*
#include "GAME1_1.h"
#include "GAME2_1.h"
#include "client__gui__guiinv.h"

*/
import "C"

import (
	"unsafe"
)

var (
	_ [unsafe.Sizeof(inventoryCell{}) - C.sizeof_nox_inventory_cell_t]struct{}
	_ [C.sizeof_nox_inventory_cell_t - unsafe.Sizeof(inventoryCell{})]struct{}
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_inventory_cell_t{}.field_4)-unsafe.Offsetof(inventoryCell{}.codes)]
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_inventory_cell_t{}.field_136)-unsafe.Offsetof(inventoryCell{}.alternate)]
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_inventory_cell_t{}.field_140)-unsafe.Offsetof(inventoryCell{}.count)]
)

//export nox_inventory_grid_storage
func nox_inventory_grid_storage() *C.nox_inventory_grid_t {
	return (*C.nox_inventory_grid_t)(unsafe.Pointer(inventoryGrid))
}

func inventoryGridCell(row, column int) *C.nox_inventory_cell_t {
	return (*C.nox_inventory_cell_t)(unsafe.Pointer(saveInventoryCell(row, column)))
}

func inventoryCellCodes(cell *C.nox_inventory_cell_t) []C.uint32_t {
	return unsafe.Slice(&cell.field_4, inventoryStackMax)
}

//export nox_xxx_clientSetAltWeapon_461550
func nox_xxx_clientSetAltWeapon_461550(cell *C.nox_inventory_cell_t) C.int {
	return C.int(setInventoryAlternate((*inventoryCell)(unsafe.Pointer(cell))))
}

//export sub_461970
func sub_461970(netCode, thingType C.int) *C.nox_inventory_cell_t {
	cell, _, _ := stackPickedUpInventoryItem_461970(uint32(netCode), uint32(thingType))
	return (*C.nox_inventory_cell_t)(unsafe.Pointer(cell))
}

//export sub_4619F0
func sub_4619F0() *C.char {
	clearInventoryAlternateMarkers_4619F0()
	lastRow := inventoryGridCell(inventoryRows-1, 0)
	offset := uintptr(inventoryRows*inventoryColumns) * C.sizeof_nox_inventory_cell_t
	return (*C.char)(unsafe.Add(unsafe.Pointer(&lastRow.field_140), offset))
}

//export sub_461B50
func sub_461B50() { compactClientInventory_461B50() }

//export sub_461E60
func sub_461E60(cell *C.nox_inventory_cell_t, stackIndex C.uint32_t) *C.nox_inventory_cell_t {
	removeInventoryStackEntry_461E60((*inventoryCell)(unsafe.Pointer(cell)), uint32(stackIndex))
	return cell
}
