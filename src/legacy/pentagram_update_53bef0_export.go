package legacy

/*
#include "GAME4_3.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/types"
)

//export nox_xxx_updateTeleportPentagram_53BEF0
func nox_xxx_updateTeleportPentagram_53BEF0(pentagram *C.nox_object_t) C.int {
	return C.int(teleportPentagramUpdateCall53BEF0(asObjectS((*nox_object_t)(pentagram))))
}

//export nox_xxx_fnPentagramTeleport_53C060
func nox_xxx_fnPentagramTeleport_53C060(unit *C.nox_object_t, destination unsafe.Pointer) {
	GetServer().S().PentagramTeleportUnit53C060(
		asObjectS((*nox_object_t)(unit)),
		(*types.Pointf)(destination),
		pentagramUpdateRuntime53BEF0(),
	)
}

//export nox_xxx_updateInvisiblePentagram_53C0C0
func nox_xxx_updateInvisiblePentagram_53C0C0(pentagram *C.nox_object_t) C.int {
	return C.int(invisiblePentagramUpdateCall53C0C0(asObjectS((*nox_object_t)(pentagram))))
}

//export sub_53C140
func sub_53C140(unit *C.nox_object_t, destination unsafe.Pointer) {
	GetServer().S().PentagramTeleportUnitInvisible53C140(
		asObjectS((*nox_object_t)(unit)),
		(*types.Pointf)(destination),
		pentagramUpdateRuntime53BEF0(),
	)
}
