package legacy

/*
#include "GAME4_2.h"
#include "noxstring.h"

typedef const nox_modifier_attrs_t object_field_const_attrs_t;
*/
import "C"

import "unsafe"

//export nox_mapgenMakeEnchantedItemNative_5221A0
func nox_mapgenMakeEnchantedItemNative_5221A0(name *C.char, ref C.uintptr_t, count C.int) *C.nox_object_t {
	return asObjectC(makeMapgenEnchantedItem(name, ref, count))
}

//export nox_xxx_mapGenMakeEnchantedItem_5221A0
func nox_xxx_mapGenMakeEnchantedItem_5221A0(name, list *C.char, count C.int) *C.uint32_t {
	item := nox_mapgenMakeEnchantedItemNative_5221A0(name, C.uintptr_t(uintptr(unsafe.Pointer(list))), count)
	return (*C.uint32_t)(unsafe.Pointer(item))
}
