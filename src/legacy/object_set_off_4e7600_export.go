package legacy

/*
#include "GAME3_3.h"
*/
import "C"

//export nox_xxx_objectSetOff_4E7600
func nox_xxx_objectSetOff_4E7600(obj *nox_object_t) C.int {
	return C.int(int32(objectSetOffRuntime4E7600(asObjectS(obj))))
}
