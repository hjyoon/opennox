package legacy

/*
#include "defs.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

//export nox_xxx_updateArachnaphobia_53DA60
func nox_xxx_updateArachnaphobia_53DA60(source *nox_object_t) {
	server.ArachnaphobiaUpdateRaw53DA60(asObjectS(source), arachnaphobiaRawRuntime53DA60())
}

//export nox_xxx_updateBreak_53DB30
func nox_xxx_updateBreak_53DB30(source *nox_object_t) {
	server.BreakUpdateRaw53DB30(asObjectS(source), stateUpdateRawRuntime53DB30())
}

//export nox_xxx_updateOpen_53DBB0
func nox_xxx_updateOpen_53DBB0(source *nox_object_t) {
	server.OpenUpdateRaw53DBB0(asObjectS(source), stateUpdateRawRuntime53DB30())
}

//export nox_xxx_updateBreakAndRemove_53DC30
func nox_xxx_updateBreakAndRemove_53DC30(source *nox_object_t) {
	server.BreakAndRemoveUpdateRaw53DC30(asObjectS(source), stateUpdateRawRuntime53DB30())
}
