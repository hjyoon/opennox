package legacy

/*
#include "GAME1_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "flag_collide_4ea400.h"
*/
import "C"

import (
	"unsafe"
)

//export sub_4EA400
func sub_4EA400(source, target *C.nox_object_t, collision *C.float) {
	flagCollideCall4EA400(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}

//export sub_4EA7A0
func sub_4EA7A0(obj *C.nox_object_t) C.int32_t {
	s := GetServer().S()
	return C.int32_t(s.FlagPickupBuffPurge4EA7A0(
		asObjectS((*nox_object_t)(obj)),
		flagPickupBuffPurgeRuntime4EA7A0(s),
	))
}
