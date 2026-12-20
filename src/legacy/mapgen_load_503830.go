package legacy

/*
#include "GAME4.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
)

//export nox_mapgenLoadNative_503830
func nox_mapgenLoadNative_503830(_ C.int) C.int {
	return C.int(bool2int(mapgenLoadCurrent503830()))
}

//export nox_mapgenLoadPlaceObject_503830
func nox_mapgenLoadPlaceObject_503830(name *C.char, bounds unsafe.Pointer) C.int {
	return C.int(bool2int(mapgenLoadPlaceObject503830(GoString(name), (*ntype.MapRegionBounds)(bounds))))
}
