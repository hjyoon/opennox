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

//export nox_xxx_spawnHecubahQuest_native_51A5A0
func nox_xxx_spawnHecubahQuest_native_51A5A0(position *C.float2) {
	questHecubahSpawnCall51A5A0((*types.Pointf)(unsafe.Pointer(position)))
}

func questHecubahSpawnCEntry51A5A0(position *types.Pointf) {
	C.nox_xxx_spawnHecubahQuest_51A5A0((*C.int)(unsafe.Pointer(position)))
}

//export nox_xxx_spawnHecubahQuest_51A5A0
func nox_xxx_spawnHecubahQuest_51A5A0(position *C.int) {
	nox_xxx_spawnHecubahQuest_native_51A5A0((*C.float2)(unsafe.Pointer(position)))
}
