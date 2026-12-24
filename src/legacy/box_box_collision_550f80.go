package legacy

/*
#include "GAME4_3.h"
#include "GAME5.h"
*/
import "C"

//export sub_550F80_go
func sub_550F80_go(first, second *nox_object_t) {
	collideBoxes(asObjectS(first), asObjectS(second), nil)
}
