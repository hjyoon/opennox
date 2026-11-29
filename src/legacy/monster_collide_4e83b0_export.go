package legacy

/*
#include "GAME3_3.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideMonsterEventProc_4E83B0
func nox_xxx_collideMonsterEventProc_4E83B0(monster, other *C.nox_object_t, collision *C.float) unsafe.Pointer {
	return monsterCollideCall4E83B0(
		asObjectS((*nox_object_t)(monster)),
		asObjectS((*nox_object_t)(other)),
		unsafe.Pointer(collision),
	)
}
