package legacy

/*
#include "GAME4_2.h"

*/
import "C"

import "unsafe"

//export nox_xxx_mapGenFreeStr_51F1F0
func nox_xxx_mapGenFreeStr_51F1F0(ref unsafe.Pointer) {
	ptr := resolveMapgenPointer(uintptr(ref))
	mapgenFreeItemSetEntry((*C.nox_mapgen_item_set_entry_legacy)(ptr))
}

//export sub_51F230
func sub_51F230(raw *C.uint8_t, file *C.FILE) C.int {
	return legacyMapgenThemeReader(unsafe.Pointer(file)).readItemSetModifiers_51F230((*C.nox_mapgen_item_set_entry_legacy)(unsafe.Pointer(raw)))
}

//export nox_xxx_genReadWeaponSet_51F030
func nox_xxx_genReadWeaponSet_51F030(raw *C.uint8_t, file *C.FILE) C.int {
	return legacyMapgenThemeReader(unsafe.Pointer(file)).readItemSet((*mapgenThemeRecord)(unsafe.Pointer(raw)), mapgenWeaponSetSlot)
}

//export nox_xxx_genReadArmorSet_51F640
func nox_xxx_genReadArmorSet_51F640(raw *C.uint8_t, file *C.FILE) C.int {
	return legacyMapgenThemeReader(unsafe.Pointer(file)).readItemSet((*mapgenThemeRecord)(unsafe.Pointer(raw)), mapgenArmorSetSlot)
}
