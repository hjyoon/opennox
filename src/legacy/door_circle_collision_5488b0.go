package legacy

/*
#include "defs.h"
#include "GAME4_3.h"
#include "GAME5.h"
*/
import "C"

//export sub_5488B0_go
func sub_5488B0_go(door, circle *nox_object_t, moveCircle C.int) {
	collideDoorWithCircle(asObjectS(door), asObjectS(circle), int32(moveCircle), nil)
}
