package legacy

/*
#include "GAME3_2.h"
#include "GAME4_2.h"
*/
import "C"

//export nox_xxx_mapgen_Doors_4D4790
func nox_xxx_mapgen_Doors_4D4790() *C.float {
	legacyMapgenLayout.placeAdjacentPortals(nil)
	return nil
}
