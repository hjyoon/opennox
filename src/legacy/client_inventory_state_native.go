package legacy

/*
#include "GAME2_1.h"
#include "GAME3_3.h"

typedef const nox_draw_viewport_t nox_const_inventory_viewport;
typedef const nox_inventory_cell_t nox_const_inventory_cell;

*/
import "C"

import (
	"encoding/binary"
	"unsafe"
)

//export nox_client_inventory_viewport_native
func nox_client_inventory_viewport_native() *C.nox_const_inventory_viewport {
	return (*C.nox_const_inventory_viewport)(inventoryViewportNative().C())
}

//export nox_client_inventory_get_dragged
func nox_client_inventory_get_dragged() *nox_drawable {
	return (*nox_drawable)(clientInventoryDragged.C())
}

//export nox_client_inventory_set_dragged
func nox_client_inventory_set_dragged(drawable *nox_drawable) {
	setInventoryDragged(asDrawable(drawable))
}

//export nox_client_inventory_animation_state
func nox_client_inventory_animation_state() C.int {
	return C.int(Nox_client_inventoryAnimationState())
}

//export nox_client_inventory_animation_offset
func nox_client_inventory_animation_offset() C.int {
	return C.int(Nox_client_inventoryAnimationOffset())
}

//export nox_client_inventory_has_dragged
func nox_client_inventory_has_dragged() C.int {
	return C.int(bool2int(Nox_client_inventoryHasDragged()))
}

//export nox_inventory_cell_last_net_code_4657E0
func nox_inventory_cell_last_net_code_4657E0(cell *C.nox_const_inventory_cell) C.uint32_t {
	if cell == nil {
		return 0
	}
	const codes = int(unsafe.Offsetof(C.nox_inventory_cell_t{}.field_140)-unsafe.Offsetof(C.nox_inventory_cell_t{}.field_4)) / 4
	count := int(cell.field_140)
	if count == 0 || count > codes {
		return 0
	}
	return unsafe.Slice(&cell.field_4, codes)[count-1]
}

//export sub_461520
func sub_461520() *C.char {
	initPlayerColors461520()
	return nil
}

//export sub_4615C0
func sub_4615C0() *nox_drawable {
	return (*nox_drawable)(inventoryEquippedWeaponDrawable().C())
}

//export nox_xxx_send2ServInvenFail_461630
func nox_xxx_send2ServInvenFail_461630(code C.short) C.int {
	packet := [3]byte{0xf1}
	binary.LittleEndian.PutUint16(packet[1:], uint16(code))
	return nox_xxx_netClientSend2_4E53C0(31, C.nox_important_payload_t(unsafe.Pointer(&packet[0])), C.int(len(packet)), nil, 0)
}
