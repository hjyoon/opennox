package legacy

/*
#include "GAME4_3.h"
*/
import "C"

import (
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_updateBlackPowderBarrel_53C9A0
func nox_xxx_updateBlackPowderBarrel_53C9A0(source *nox_object_t) {
	blackPowderBarrelUpdateCall53C9A0(asObjectS(source))
}

func blackPowderBarrelC53C9A0(source *server.Object) {
	C.nox_xxx_updateBlackPowderBarrel_53C9A0(asObjectC(source))
}
