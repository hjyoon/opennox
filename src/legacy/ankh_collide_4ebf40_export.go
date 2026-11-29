package legacy

/*
#include <stdint.h>

#include "ankh_collide_4ebf40.h"
#include "memmap.h"

typedef struct float2 float2;
int nox_xxx_netSendPointFx_522FF0(char code, float2* position);

*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_collideAnkhQuest_4EBF40
func nox_xxx_collideAnkhQuest_4EBF40(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	ankhCollideCall4EBF40(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
