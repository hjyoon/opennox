package legacy

/*
#include "defs.h"
*/
import "C"

import (
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_updateAntiSpellProj_53BB00
func nox_xxx_updateAntiSpellProj_53BB00(missile *nox_object_t) {
	server.AntiSpellProjectileRaw53BB00(asObjectS(missile), antiSpellProjectileRuntime53BB00())
}

//export sub_53BD10
func sub_53BD10(candidate, missile *nox_object_t) {
	server.AntiSpellCandidateRaw53BD10(asObjectS(candidate), asObjectS(missile), antiSpellProjectileRuntime53BB00())
}
