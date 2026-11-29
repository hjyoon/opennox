package legacy

/*
#include "GAME3_3.h"
*/
import "C"

import "unsafe"

//export sub_4E23C0
func sub_4E23C0(target, source, weapon *C.nox_object_t, damage, typ C.int32_t) C.int32_t {
	return C.int32_t(rawSkeletonDamageNative4E23C0(unsafe.Pointer(target), unsafe.Pointer(source), unsafe.Pointer(weapon), int32(damage), int32(typ)))
}
