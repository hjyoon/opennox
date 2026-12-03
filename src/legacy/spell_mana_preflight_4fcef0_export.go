package legacy

/*
#include "spell_mana_preflight_4fcef0.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func spellManaPreflightExportCall4FCEF0(caster *server.Object, spellIDs *int32, spellCount int32) int32 {
	return int32(C.nox_xxx_spellCheckSmth_4FCEF0(
		asObjectC(caster),
		(*C.int32_t)(unsafe.Pointer(spellIDs)),
		C.int32_t(spellCount),
	))
}

//export nox_xxx_spellCheckSmth_4FCEF0
func nox_xxx_spellCheckSmth_4FCEF0(
	caster *C.nox_object_t,
	spellIDs *C.int32_t,
	spellCount C.int32_t,
) C.int32_t {
	return C.int32_t(GetServer().S().HasEnoughManaForSpells_4FCEF0(
		asObjectS((*nox_object_t)(caster)),
		(*int32)(unsafe.Pointer(spellIDs)),
		int32(spellCount),
	))
}
