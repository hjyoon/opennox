package legacy

/*
#include "GAME3_3.h"
#include "GAME4_1.h"
*/
import "C"

//export sub_51B810
func sub_51B810(obj *C.nox_object_t) {
	IntegrateObjectMotion_51B810(asObjectS(obj))
}

//export nox_xxx_updateFallLogic_51B870
func nox_xxx_updateFallLogic_51B870(obj *C.nox_object_t) {
	Nox_xxx_updateFallLogic_51B870(asObjectS(obj))
}

//export nox_xxx_objectUnkUpdateCoords_4E7290
func nox_xxx_objectUnkUpdateCoords_4E7290(obj *C.nox_object_t) *C.nox_object_t {
	if obj != nil {
		asObjectS(obj).UpdateColliderAtCurrentPosition_4E7290()
	}
	return obj
}

//export sub_4E7350
func sub_4E7350(obj *C.nox_object_t) *C.nox_object_t {
	if obj != nil {
		asObjectS(obj).UpdateColliderAtNextPosition_4E7350()
	}
	return obj
}

//export sub_4E7410
func sub_4E7410(obj *C.nox_object_t) C.int {
	if obj == nil {
		return 0
	}
	return C.int(asObjectS(obj).ColliderBoundsAllowed_4E7410())
}
