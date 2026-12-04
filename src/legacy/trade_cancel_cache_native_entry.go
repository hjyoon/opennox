package legacy

/*
#include "GAME4_1.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_shopCancelSession_510DC0
func nox_xxx_shopCancelSession_510DC0(ptr unsafe.Pointer) {
	Nox_xxx_shopCancelSession_510DC0((*server.TradeSession)(ptr))
}

//export sub_510E20
func sub_510E20(playerIndex C.int) { ReleaseCachedQuestShopSession_510E20(int(playerIndex)) }
