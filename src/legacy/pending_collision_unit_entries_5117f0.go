package legacy

/*
#include "GAME4_1.h"
*/
import "C"

import "unsafe"

//export sub_5117F0
func sub_5117F0(obj *C.nox_object_t) C.char {
	return C.char(enqueueUnitCollision5117F0(asObjectS(obj), pendingCollisionEnqueue537610))
}

//export nox_xxx_unit_511810
func nox_xxx_unit_511810(obj *C.nox_object_t) {
	removeUnitCollisionInWorld_511810(asObjectS(obj), nil)
}

//export sub_51B860
func sub_51B860(obj *C.nox_object_t) C.char {
	if obj == nil {
		return 0
	}
	return C.char(pendingCollisionEnqueue537610(asObjectS(obj)))
}

//export nox_enqueue_wall_collision_51B860
func nox_enqueue_wall_collision_51B860(obj *C.nox_object_t, _ unsafe.Pointer) {
	sub_51B860(obj)
}
