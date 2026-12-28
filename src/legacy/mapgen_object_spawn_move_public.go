package legacy

/*
#include "GAME4_2.h"
#include "xfer_door_4f4cb0.h"

*/
import "C"

import "unsafe"

//export nox_xxx_mapGenGetObjID_527940
func nox_xxx_mapGenGetObjID_527940(name *C.char) C.int {
	if name == nil {
		return 0
	}
	selectMapgenObjectTypeByName_527940(GoString(name), nil)
	return 1
}

//export nox_xxx_mapGenPlaceObj_5279B0
func nox_xxx_mapGenPlaceObj_5279B0(position *C.float2) *C.nox_object_t {
	return asObjectC(spawnMapgenObject((*mapgenWorldPoint)(unsafe.Pointer(position)), nil))
}

//export nox_xxx_mapGenMoveObject_527A10
func nox_xxx_mapGenMoveObject_527A10(obj *C.nox_object_t, position *C.float2) *C.nox_object_t {
	return asObjectC(moveMapgenObject(asObjectS(obj), (*mapgenWorldPoint)(unsafe.Pointer(position)), nil))
}
