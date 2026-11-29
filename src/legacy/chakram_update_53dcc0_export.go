package legacy

/*
#include "chakram_update_53dcc0.h"
*/
import "C"

//export nox_xxx_updateChakramInMotion_53DCC0
func nox_xxx_updateChakramInMotion_53DCC0(source *C.nox_object_t) {
	chakramInMotionUpdateNative53DCC0(asObjectS((*nox_object_t)(source)))
}
