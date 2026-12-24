package legacy

/*
#include "GAME4_3.h"
*/
import "C"

//export nox_xxx_updateDoor_53AC50
func nox_xxx_updateDoor_53AC50(door *nox_object_t) C.char {
	return C.char(doorUpdateResult53AC50(asObjectS(door), nil))
}
