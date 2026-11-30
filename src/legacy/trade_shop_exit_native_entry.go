package legacy

/*
#include "GAME4_1.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_shopExit_50F4C0
func nox_xxx_shopExit_50F4C0(ptr unsafe.Pointer) { shopExit50F4C0((*server.TradeSession)(ptr)) }
