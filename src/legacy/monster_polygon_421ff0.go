package legacy

/*
#include "GAME1_1.h"
*/
import "C"

//export nox_xxx_monsterPolygonEnter_421FF0
func nox_xxx_monsterPolygonEnter_421FF0(unit *nox_object_t) {
	Nox_xxx_monsterPolygonEnter_421FF0(asObjectS(unit))
}
