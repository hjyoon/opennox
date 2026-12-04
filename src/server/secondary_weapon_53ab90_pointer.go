package server

import "unsafe"

func storeSecondaryWeaponABI32(update *PlayerUpdateData, item *Object) {
	if unsafe.Sizeof(uintptr(0)) == 4 {
		update.SecondaryWeaponPE32 = uint32(uintptr(unsafe.Pointer(item)))
	}
}
