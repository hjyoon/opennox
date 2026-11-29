package legacy

/*
#include "flag_update_53ddf0.h"
*/
import "C"

//export nox_xxx_updateFlag_53DDF0
func nox_xxx_updateFlag_53DDF0(flag *C.nox_object_t) C.int {
	return C.int(flagUpdateCall53DDF0(asObjectS((*nox_object_t)(flag))))
}
