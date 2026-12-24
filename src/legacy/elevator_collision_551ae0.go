package legacy

/*
#include "GAME5.h"
*/
import "C"

//export sub_551AE0_go
func sub_551AE0_go(elevator, candidate *nox_object_t, candidateMoves C.int) {
	collideElevator(asObjectS(elevator), asObjectS(candidate), candidateMoves != 0, nil)
}
