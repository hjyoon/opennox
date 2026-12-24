package legacy

/*
#include "GAME3_1.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_prepareLightningEffects_4BAB30
func nox_xxx_prepareLightningEffects_4BAB30() C.int {
	return C.int(InitLightningEffects_4BAB30(GetClient().Cli().Things.IndByID))
}

//export sub_4BC720
func sub_4BC720(dr *nox_drawable) unsafe.Pointer {
	return asDrawable(dr).PrepareMonsterGeneratorStatus()
}

//export nox_xxx_updDrawMonsterGen_4BC920
func nox_xxx_updDrawMonsterGen_4BC920() C.int { return 1 }

//export nox_xxx_updDrawUndeadKiller_4CCCF0
func nox_xxx_updDrawUndeadKiller_4CCCF0() C.int { return 1 }
