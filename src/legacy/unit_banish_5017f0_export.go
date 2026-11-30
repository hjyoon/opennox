package legacy

/*
#include "unit_banish_5017f0.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func unitBanishExportCall5017F0(unit *server.Object) {
	C.nox_xxx_banishUnit_5017F0(asObjectC(unit))
}

//export nox_xxx_banishUnit_5017F0
func nox_xxx_banishUnit_5017F0(unit *C.nox_object_t) {
	unitBanishCall5017F0(asObjectS((*nox_object_t)(unit)))
}
