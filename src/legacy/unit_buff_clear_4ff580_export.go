package legacy

/*
#include "unit_buff_clear_4ff580.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

var unitBuffClearExportImpl4FF580 = unitBuffClearLegacy4FF580

func unitBuffClearExportCall4FF580(unit *server.Object) {
	C.nox_xxx_unitClearBuffs_4FF580(asObjectC(unit))
}

//export nox_xxx_unitClearBuffs_4FF580
func nox_xxx_unitClearBuffs_4FF580(unit *C.nox_object_t) {
	unitBuffClearExportImpl4FF580(asObjectS((*nox_object_t)(unit)))
}
