package legacy

/*
#include "defs.h"
#include "noxstring.h"
*/
import "C"

import "unsafe"

//export nox_xxx_itemGetName_4E77E0_obj_util
func nox_xxx_itemGetName_4E77E0_obj_util(obj *nox_object_t) *wchar2_t {
	return (*wchar2_t)(unsafe.Pointer(objectItemNameNative4E77E0(asObjectS(obj))))
}
