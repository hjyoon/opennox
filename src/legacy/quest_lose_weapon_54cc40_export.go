package legacy

/*
#include "GAME5.h"
*/
import "C"

import (
	"github.com/opennox/opennox/v1/server"
)

func questLoseWeaponCEntry54CC40(unit *server.Object) {
	C.sub_54CC40(asObjectC(unit))
}

//export nox_server_questLoseWeapon_native_54CC40
func nox_server_questLoseWeapon_native_54CC40(unit *nox_object_t) {
	questLoseWeapon54CC40(asObjectS(unit))
}
