package legacy

/*
#include "home_base_collide_4ebb80.h"

typedef struct float2 float2;
int nox_xxx_netSendPointFx_522FF0(char code, float2* position);
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideHomeBase_4EBB80
func nox_xxx_collideHomeBase_4EBB80(
	homeBase, other *C.nox_object_t,
	collision *C.float,
) C.uint32_t {
	return C.uint32_t(homeBaseCollideCall4EBB80(
		asObjectS((*nox_object_t)(homeBase)),
		asObjectS((*nox_object_t)(other)),
		unsafe.Pointer(collision),
	))
}
