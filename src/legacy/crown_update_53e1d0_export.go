package legacy

/*
#include "crown_update_53e1d0.h"
*/
import "C"

import (
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_updateCrown_53E1D0
func nox_xxx_updateCrown_53E1D0(crown *C.nox_object_t) {
	crownUpdateNative53E1D0(asObjectS((*nox_object_t)(crown)))
}

//export nox_server_crownUpdateDataSetPickupTarget_53E1D0
func nox_server_crownUpdateDataSetPickupTarget_53E1D0(
	crown, target *C.nox_object_t,
) {
	obj := asObjectS((*nox_object_t)(crown))
	update := (*server.CrownUpdateData)(obj.UpdateData)
	update.PickupTarget = asObjectS((*nox_object_t)(target))
}
