package legacy

/*
#include "GAME3_2.h"
#include "cgo_const.h"

typedef const nox_object_t modifier_engage_const_item_t;
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_enchantItemTestInventory_4DFBB0
func nox_xxx_enchantItemTestInventory_4DFBB0(owner *nox_object_t, flag C.uint8_t) C.int {
	return C.int(bool2int(enchantItemTestInventoryNative4DFBB0(asObjectS(owner), byte(flag))))
}

var modifierEngagementIDs = [...]unsafe.Pointer{
	C.sub_4DFB50,
	C.sub_4DFB80,
	C.nox_xxx_effectSpeedEngage_4DFC30,
	C.nox_xxx_effectSpeedDisengage_4DFCA0,
	C.sub_4DFD10,
	C.nox_xxx_modifFireProtection_4DFD40,
	C.nox_xxx_buff_4DFD80,
	C.sub_4DFDB0,
	C.nox_xxx_checkPoisonProtectEnch_4DFDE0,
	C.sub_4DFE10,
	C.sub_4E0140,
	C.sub_4E0170,
}

//export sub_4DFB50
func sub_4DFB50(effect unsafe.Pointer, owner *nox_object_t, item *C.modifier_engage_const_item_t) {
	engageBrilliance_4DFB50((*server.ModifierEff)(effect),
		asObjectS(owner), (*server.Object)(unsafe.Pointer(item)))
}

//export sub_4DFB80
func sub_4DFB80(effect unsafe.Pointer, owner *nox_object_t, item *C.modifier_engage_const_item_t) {
	disengageBrilliance_4DFB80((*server.ModifierEff)(effect),
		asObjectS(owner), (*server.Object)(unsafe.Pointer(item)))
}

//export nox_xxx_effectSpeedEngage_4DFC30
func nox_xxx_effectSpeedEngage_4DFC30(effect unsafe.Pointer, owner *nox_object_t, item *C.modifier_engage_const_item_t) {
	engageSpeed_4DFC30((*server.ModifierEff)(effect),
		asObjectS(owner), (*server.Object)(unsafe.Pointer(item)))
}

//export nox_xxx_effectSpeedDisengage_4DFCA0
func nox_xxx_effectSpeedDisengage_4DFCA0(effect unsafe.Pointer, owner *nox_object_t, item *C.modifier_engage_const_item_t) {
	disengageSpeed_4DFCA0((*server.ModifierEff)(effect),
		asObjectS(owner), (*server.Object)(unsafe.Pointer(item)))
}

//export sub_4DFD10
func sub_4DFD10(effect unsafe.Pointer, owner *nox_object_t, item *C.modifier_engage_const_item_t) {
	engageFireProtection_4DFD10((*server.ModifierEff)(effect),
		asObjectS(owner), (*server.Object)(unsafe.Pointer(item)))
}

//export nox_xxx_modifFireProtection_4DFD40
func nox_xxx_modifFireProtection_4DFD40(effect unsafe.Pointer, owner *nox_object_t, item *C.modifier_engage_const_item_t) {
	disengageFireProtection_4DFD40((*server.ModifierEff)(effect),
		asObjectS(owner), (*server.Object)(unsafe.Pointer(item)))
}

//export nox_xxx_buff_4DFD80
func nox_xxx_buff_4DFD80(effect unsafe.Pointer, owner *nox_object_t, item *C.modifier_engage_const_item_t) {
	engageLightningProtection_4DFD80((*server.ModifierEff)(effect),
		asObjectS(owner), (*server.Object)(unsafe.Pointer(item)))
}

//export sub_4DFDB0
func sub_4DFDB0(effect unsafe.Pointer, owner *nox_object_t, item *C.modifier_engage_const_item_t) {
	disengageLightningProtection_4DFDB0((*server.ModifierEff)(effect),
		asObjectS(owner), (*server.Object)(unsafe.Pointer(item)))
}

//export nox_xxx_checkPoisonProtectEnch_4DFDE0
func nox_xxx_checkPoisonProtectEnch_4DFDE0(effect unsafe.Pointer, owner *nox_object_t, item *C.modifier_engage_const_item_t) {
	engagePoisonProtection_4DFDE0((*server.ModifierEff)(effect),
		asObjectS(owner), (*server.Object)(unsafe.Pointer(item)))
}

//export sub_4DFE10
func sub_4DFE10(effect unsafe.Pointer, owner *nox_object_t, item *C.modifier_engage_const_item_t) {
	disengagePoisonProtection_4DFE10((*server.ModifierEff)(effect),
		asObjectS(owner), (*server.Object)(unsafe.Pointer(item)))
}

//export sub_4E0140
func sub_4E0140(effect unsafe.Pointer, owner *nox_object_t, item *C.modifier_engage_const_item_t) {
	engageRegeneration_4E0140((*server.ModifierEff)(effect),
		asObjectS(owner), (*server.Object)(unsafe.Pointer(item)))
}

//export sub_4E0170
func sub_4E0170(effect unsafe.Pointer, owner *nox_object_t, item *C.modifier_engage_const_item_t) {
	disengageRegeneration_4E0170((*server.ModifierEff)(effect),
		asObjectS(owner), (*server.Object)(unsafe.Pointer(item)))
}
