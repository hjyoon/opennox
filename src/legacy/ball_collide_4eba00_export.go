package legacy

/*
#include "ball_collide_4eba00.h"

int sub_4196D0(void* object_team, void* team, int net_code, int flags);
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

var ballCollideCall4EBA00 = func(ball, target *server.Object, collision unsafe.Pointer) {
	s := GetServer().S()
	s.BallCollide4EBA00(
		ball,
		target,
		(*types.Pointf)(collision),
		ballCollideRuntime4EBA00(s),
	)
}

//export nox_xxx_collideBall_4EBA00
func nox_xxx_collideBall_4EBA00(
	ball, target *C.nox_object_t,
	collision *C.float,
) {
	ballCollideCall4EBA00(
		asObjectS((*nox_object_t)(ball)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
