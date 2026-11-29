package legacy

/*
#include "defs.h"
*/
import "C"

import (
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_spellFlyUpdate_53B940
func nox_xxx_spellFlyUpdate_53B940(missile *nox_object_t) {
	server.SpellProjectileUpdateRaw53B940(asObjectS(missile), spellProjectileUpdateRuntime53B940())
}
