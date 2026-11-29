package legacy

/*
#include "GAME3_2.h"
*/
import "C"

func mapgenGenerationStep() int { return int(nox_xxx_mapGenStep_4D44E0()) }

//export nox_xxx_mapGenStart_4D4320
func nox_xxx_mapGenStart_4D4320() C.int {
	return C.int(startMapGeneration(mapgenGenerationStep))
}

//export nox_xxx_mapGenStartAlt_4D5F30
func nox_xxx_mapGenStartAlt_4D5F30() C.int {
	return C.int(startMapGenerationAlt(mapgenGenerationStep))
}
