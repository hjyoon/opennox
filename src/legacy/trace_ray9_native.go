package legacy

/*
#include "GAME4_3.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

// GAME.EXE 005374B0 traces through nearby windows and includes doors.
var traceRayMapCall5374B0 = nox_xxx_mapTraceRay_535250

//export nox_xxx_traceRay_5374B0
func nox_xxx_traceRay_5374B0(line *C.float4) C.int {
	return C.int(traceRayMapCall5374B0(line, nil, nil, C.char(server.MapTraceIncludeDoors|server.MapTraceIgnoreNearbyWindows)))
}
