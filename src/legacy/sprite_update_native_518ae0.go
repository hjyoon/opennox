package legacy

/*
#include "defs.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "GAME3_3.h"
#include "common__net_list.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_netSpriteUpdate_518AE0
func nox_xxx_netSpriteUpdate_518AE0(recipient *C.nox_object_t, player C.int, unit *C.uint32_t) C.int {
	return C.int(NetSpriteUpdate518AE0(asObjectS(recipient), int32(player), (*server.Object)(unsafe.Pointer(unit))))
}
