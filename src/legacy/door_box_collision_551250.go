package legacy

/*
#include "GAME4_3.h"
#include "GAME5.h"
*/
import "C"

//export sub_551250_go
func sub_551250_go(door, box *nox_object_t, moveBox C.int) {
	collideDoorWithBox(asObjectS(door), asObjectS(box), int32(moveBox), nil)
}
