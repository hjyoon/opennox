package legacy

/*
#include "GAME4_3.h"
*/
import "C"

import (
	"github.com/opennox/libs/spell"
)

//export nox_xxx_castPixies_540440
func nox_xxx_castPixies_540440(id C.int, source, owner, caster *nox_object_t, args *C.nox_spell_accept_arg_t, level C.int) C.int {
	return C.int(CastPixies540440(GetServer(), spell.ID(id), asObjectS(owner), asObjectS(caster), int(level)))
}
