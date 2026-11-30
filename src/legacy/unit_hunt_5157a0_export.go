package legacy

/*
#include "unit_hunt_5157a0.h"
*/
import "C"

//export nox_xxx_unitHunt_5157A0
func nox_xxx_unitHunt_5157A0(unit *C.nox_object_t) {
	unitHuntCall5157A0(asObjectS(unit))
}

//export nox_server_unit_hunt_5157a0
func nox_server_unit_hunt_5157a0(unit *C.nox_object_t) {
	nox_xxx_unitHunt_5157A0(unit)
}
