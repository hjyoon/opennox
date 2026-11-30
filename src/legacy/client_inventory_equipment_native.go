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
	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_461F90
func sub_461F90(code C.int) *C.nox_drawable {
	return (*C.nox_drawable)(detachEquippedInventoryDrawable(uint32(code)).C())
}

//export sub_4622E0
func sub_4622E0(drawable *C.nox_drawable) C.int {
	return C.int(inventoryEquipmentSlot(asDrawable(drawable)))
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
	return (*C.nox_drawable)(insertEquippedInventoryDrawable(asDrawable(drawable), int(slot)).C())
}

func clientInventoryAlternateCell() *C.nox_inventory_cell_t {
	return (*C.nox_inventory_cell_t)(globalStateNativePointer(2))
}

//export sub_4624D0
func sub_4624D0(code C.int) C.int {
	return C.int(dequipClientInventoryCode(uint32(code)))
}

//export sub_4625D0
func sub_4625D0(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawInventoryAlternateWeapon(asWindow(win)))
}

//export sub_4626C0
func sub_4626C0(drawable *C.inventory_const_drawable_t) C.double {
	return clientInventoryPreHitAmount((*nox_drawable)(unsafe.Pointer(drawable)), unsafe.Pointer(C.nox_xxx_lightngEffect_4E06F0))
}

//export sub_462700
func sub_462700(drawable *C.inventory_const_drawable_t) C.double {
	return clientInventoryPreHitAmount((*nox_drawable)(unsafe.Pointer(drawable)), unsafe.Pointer(C.nox_xxx_fireEffect_4E0550))
}

func clientInventoryPreHitAmount(drawable *nox_drawable, effect unsafe.Pointer) C.double {
	if drawable == nil || drawable.flags28&0x13001000 == 0 {
		return 0
	}
	item := drawableItemData(drawable)
	for _, modifier := range [2]unsafe.Pointer{item.Field_110, item.Field_111} {
		if modifier != nil && nox_modifier_effect_getPreHitFunc(modifier) == effect {
			return C.double(nox_modifier_effect_getPreHitFloat(modifier))
		}
	}
	return 0
}

//export sub_463370
func sub_463370(win *C.nox_window, pos *C.nox_point, output *C.uint32_t) C.int {
	x, y := meterWindowPosition(win)
	out := unsafe.Slice(output, 2)
	out[0] = C.uint32_t(pos.x) - C.uint32_t(x)
	out[1] = C.uint32_t(pos.y) - C.uint32_t(y)
	return C.int(out[1])
}

//export sub_4633B0
func sub_4633B0(drawable *C.inventory_const_drawable_t, current, maximum *C.float) {
	item := (*nox_drawable)(unsafe.Pointer(drawable))
	*current = C.float(item.field_73_1)
	*maximum = C.float(item.field_73_2)
	if item.flags28&0x13001000 == 0 {
		return
	}
	modifier := drawableItemData(item).Field_109
	if modifier != nil && nox_modifier_effect_getDefendFunc(modifier) == unsafe.Pointer(C.sub_4E0380) {
		multiplier := float64(nox_modifier_effect_getDefendFloat(modifier))
		*current = C.float(nox_float2int(C.float(float64(*current) * multiplier)))
		*maximum = C.float(nox_float2int(C.float(float64(*maximum) * multiplier)))
	}
}

//export sub_463420
func sub_463420(value C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1050012) = uint32(value)
	return value
}
