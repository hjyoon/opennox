package legacy

/*
#include "client__gui__guiinv.h"
*/
import "C"

import "unsafe"

var inventoryState = (*C.nox_inventory_state_t)(unsafe.Pointer(inventoryOwner))

var (
	_ [unsafe.Sizeof(inventoryRuntimeOwner{}) - C.sizeof_nox_inventory_state_t]struct{}
	_ [C.sizeof_nox_inventory_state_t - unsafe.Sizeof(inventoryRuntimeOwner{})]struct{}
)

//export nox_inventory_state_storage
func nox_inventory_state_storage() *C.nox_inventory_state_t { return inventoryState }
