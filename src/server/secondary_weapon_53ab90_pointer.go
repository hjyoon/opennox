package server

import "unsafe"

func storeSecondaryWeaponABI32(update *PlayerUpdateData, item *Object) {
	if unsafe.Sizeof(uintptr(0)) == 4 {
		update.Field27 = uint32(uintptr(unsafe.Pointer(item)))
	}
}
