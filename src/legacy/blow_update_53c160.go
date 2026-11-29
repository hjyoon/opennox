package legacy

/*
#include "defs.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

//export nox_xxx_updateBlow_53C160
func nox_xxx_updateBlow_53C160(source *nox_object_t) {
	server.BlowUpdateRaw53C160(asObjectS(source), blowUpdateRuntime53C160())
}

//export sub_53C240
func sub_53C240(candidate, source *nox_object_t) {
	server.BlowCandidateRaw53C240(asObjectS(candidate), asObjectS(source), blowUpdateRuntime53C160())
}
