package legacy

/*
#include "GAME3_3.h"
#include "GAME4_1.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/types"
)

//export nox_xxx_spawnNecroQuest_native_51A7A0
func nox_xxx_spawnNecroQuest_native_51A7A0(position *C.float2) {
	// Preserve the late position dereference, including failed allocation with
	// a null position; conversion here only carries the native address.
	questNecroSpawnCall51A7A0((*types.Pointf)(unsafe.Pointer(position)))
}

func questNecroSpawnCEntry51A7A0(position *types.Pointf) {
	C.nox_xxx_spawnNecroQuest_51A7A0((*C.int)(unsafe.Pointer(position)))
}

//export nox_xxx_spawnNecroQuest_51A7A0
func nox_xxx_spawnNecroQuest_51A7A0(position *C.int) {
	nox_xxx_spawnNecroQuest_native_51A7A0((*C.float2)(unsafe.Pointer(position)))
}
