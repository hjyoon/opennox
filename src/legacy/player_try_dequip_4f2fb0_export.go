package legacy

/*
#include "player_try_dequip_4f2fb0.h"
#include "GAME4_3.h"
#include "cgo_const.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func playerTryDequipExportCall4F2FB0(owner, item *server.Object) int32 {
	return int32(C.nox_xxx_playerTryDequip_4F2FB0(asObjectC(owner), asObjectC(item)))
}

//export nox_xxx_playerTryDequip_4F2FB0
func nox_xxx_playerTryDequip_4F2FB0(owner *nox_object_t, item *C.nox_cgo_const_object_t) C.int32_t {
	return C.int32_t(playerTryDequipCall4F2FB0(
		asObjectS(owner),
		asObjectS(item),
	))
}
