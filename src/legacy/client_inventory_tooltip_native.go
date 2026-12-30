package legacy

/*
#include "client__gui__guiinv.h"
#include "client__gui__guimsg.h"
#include "common__object__modifier.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
)

//export sub_462740
func sub_462740() C.int {
	return C.int(bool2int(closeInventoryIdentify_462740()))
}

//export sub_466160
func sub_466160() C.int { return C.int(inventoryToggleTooltip_466160()) }

//export sub_4661D0
func sub_4661D0() C.int { return C.int(inventoryAlternateTooltip_4661D0()) }

//export nox_inventory_prepare_tooltip_drawable_466660
func nox_inventory_prepare_tooltip_drawable_466660(cell *C.nox_inventory_cell_t) *C.nox_drawable {
	return (*C.nox_drawable)(inventoryTooltipDrawable((*inventoryCell)(unsafe.Pointer(cell))).C())
}

//export sub_466660
func sub_466660(_ C.int, point *C.int2) *C.wchar2_t {
	return (*C.wchar2_t)(unsafe.Pointer(inventoryTooltipText_466660((*ntype.Point32)(unsafe.Pointer(point)))))
}

//export nox_xxx_inventroryOnHovewerSub_4667E0
func nox_xxx_inventroryOnHovewerSub_4667E0(control, event C.int, packed C.uint) C.int {
	return C.int(inventoryStatusTooltip_4667E0(uint32(packed)))
}

//export sub_466E20
func sub_466E20(id *C.uint32_t) C.int {
	return C.int(inventoryPanelButtonTooltip_466E20(uint32(*id)))
}

//export nox_xxx_inventoryNameSignInit_4671E0
func nox_xxx_inventoryNameSignInit_4671E0() C.int {
	return C.int(Nox_xxx_j_inventoryNameSignInit_467460())
}

//export sub_467750
func sub_467750(code C.int, rejected C.char) C.int {
	return C.int(syncAlternateWeaponSelection_467750(uint32(code), byte(rejected)))
}
