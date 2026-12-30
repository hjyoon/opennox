package legacy

/*
#include "GAME2_1.h"
#include "GAME3_2.h"

typedef const nox_drawable inventory_const_drawable_t;
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/common/ntype"
)

//export sub_461F90
func sub_461F90(code C.int) *C.nox_drawable {
	return (*C.nox_drawable)(detachEquippedInventoryDrawable_461F90(uint32(code)).C())
}

//export sub_4622E0
func sub_4622E0(drawable *C.nox_drawable) C.int {
	return C.int(inventoryEquipmentSlot_4622E0(asDrawable(drawable)))
}

func clientInventorySendPacket(packet []byte) C.int { return C.int(queueInventoryPacket(packet)) }

func clientInventorySendItem(op netmsg.Op, drawable *nox_drawable) C.int {
	return C.int(sendInventoryItem(op, asDrawable(drawable)))
}

//export nox_xxx_clientEquip_4623B0
func nox_xxx_clientEquip_4623B0(drawable *C.nox_drawable) C.int {
	return clientInventorySendItem(netmsg.MSG_TRY_EQUIP, drawable)
}

//export nox_xxx_clientDequip_464B70
func nox_xxx_clientDequip_464B70(drawable *C.nox_drawable) C.int {
	return clientInventorySendItem(netmsg.MSG_TRY_DEQUIP, drawable)
}

//export sub_4623E0
func sub_4623E0(drawable *C.nox_drawable, slot C.int) *C.nox_drawable {
	return (*C.nox_drawable)(insertEquippedInventoryDrawable_4623E0(asDrawable(drawable), int(slot)).C())
}

func clientInventoryAlternateCell() *C.nox_inventory_cell_t {
	return (*C.nox_inventory_cell_t)(globalStateNativePointer(2))
}

//export sub_4624D0
func sub_4624D0(code C.int) C.int {
	return C.int(applyInventoryDequipReport_4624D0(uint32(code)))
}

//export sub_4625D0
func sub_4625D0(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawInventoryAlternateWeapon_4625D0(asWindow(win)))
}

//export sub_4626C0
func sub_4626C0(drawable *C.inventory_const_drawable_t) C.double {
	return C.double(inventoryLightningHitModifierAmount_4626C0(asDrawable((*nox_drawable)(unsafe.Pointer(drawable)))))
}

//export sub_462700
func sub_462700(drawable *C.inventory_const_drawable_t) C.double {
	return C.double(inventoryFireHitModifierAmount_462700(asDrawable((*nox_drawable)(unsafe.Pointer(drawable)))))
}

//export sub_463370
func sub_463370(win *C.nox_window, pos *C.nox_point, output *C.uint32_t) C.int {
	x, y := meterWindowPosition(win)
	origin := ntype.Point32{X: int32(x), Y: int32(y)}
	return C.int(inventoryPointerWindowCoordinates_463370(origin, (*ntype.Point32)(unsafe.Pointer(pos)), (*ntype.Point32)(unsafe.Pointer(output))))
}

//export sub_4633B0
func sub_4633B0(drawable *C.inventory_const_drawable_t, current, maximum *C.float) {
	now, max := inventoryIdentifyDurability_4633B0(asDrawable((*nox_drawable)(unsafe.Pointer(drawable))))
	*current, *maximum = C.float(now), C.float(max)
}

//export sub_463420
func sub_463420(value C.int) C.int {
	setInventoryQuestExtraLives_463420(uint32(value))
	return value
}
