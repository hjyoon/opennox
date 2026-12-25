package legacy

/*
#include "GAME1_1.h"
#include "GAME1_2.h"
*/
import "C"

//export nox_server_mapRWPolygons_428CD0
func nox_server_mapRWPolygons_428CD0(region C.int) C.int {
	return C.int(bool2int(mapRWPolygons(nil, region != 0, nil) == nil))
}
