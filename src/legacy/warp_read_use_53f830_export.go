package legacy

/*
#include <stdint.h>

#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_3.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func warpReadUseExportCall53F830(owner, readable *server.Object) int32 {
	return int32(C.sub_53F830(
		asObjectC(owner),
		asObjectC(readable),
	))
}

//export sub_53F830
func sub_53F830(
	owner, readable *C.nox_object_t,
) C.int32_t {
	return C.int32_t(useWarpReadLegacy53F830(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(readable)),
	))
}
