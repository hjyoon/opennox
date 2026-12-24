package legacy

/*
#include "defs.h"
#include "GAME5.h"
*/
import "C"

//export sub_5504B0_go
func sub_5504B0_go(obj *nox_object_t) {
	collideBoxWithWall(asObjectS(obj), nil)
}
