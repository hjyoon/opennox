package legacy

/*
#include "defs.h"
*/
import "C"

import (
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

var callRawMagicMissileCollision53BDA0 = func(missile *server.Object) int32 {
	return int32(ccall.CallIntPtr3(missile.Collide, missile.CObj(), nil, nil))
}

//export nox_xxx_updateMagicMissile_53BDA0
func nox_xxx_updateMagicMissile_53BDA0(missile *nox_object_t) C.int {
	return C.int(server.MagicMissileUpdateRaw53BDA0(asObjectS(missile), magicMissileUpdateRuntime53BDA0()))
}
