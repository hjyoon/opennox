package legacy

/*
#include "unit_buff_update_4ff620.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

var unitBuffUpdateExportImpl4FF620 = unitBuffUpdateLegacy4FF620

func unitBuffUpdateExportCall4FF620(unit *server.Object) {
	C.nox_xxx_updateUnitBuffs_4FF620(asObjectC(unit))
}

//export nox_xxx_updateUnitBuffs_4FF620
func nox_xxx_updateUnitBuffs_4FF620(unit *C.nox_object_t) {
	unitBuffUpdateExportImpl4FF620(asObjectS((*nox_object_t)(unit)))
}
