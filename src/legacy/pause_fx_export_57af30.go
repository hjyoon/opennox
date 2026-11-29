package legacy

/*
#include <stdbool.h>

#include "common__gamemech__pausefx.h"
#include "GAME5_2.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func pauseFXStartExportCall57AF30(unit *server.Object, mode int32) {
	C.sub_57AF30(asObjectC(unit), C.int(mode))
}

//export sub_57AF30
func sub_57AF30(unit *C.nox_object_t, mode C.int) {
	pauseFXStartCall57AF30(
		asObjectS((*nox_object_t)(unit)),
		int32(mode),
	)
}

//export nox_xxx_get_57AF20
func nox_xxx_get_57AF20() C.int {
	if pauseFXStateNative57AF30.active {
		return 1
	}
	return 0
}

//export sub_57B0A0
func sub_57B0A0() {
	pauseFXFinishCall57B0A0()
}

//export sub_57B140
func sub_57B140() C.bool {
	return C.bool(pauseFXExpired57B140(
		&pauseFXStateNative57AF30,
		PlatformTicks(),
	))
}

//export nox_xxx___Getcvt_57B180
func nox_xxx___Getcvt_57B180() C.longlong {
	return C.longlong(pauseFXStateNative57AF30.started)
}
