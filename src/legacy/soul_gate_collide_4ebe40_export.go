package legacy

/*
#include "soul_gate_collide_4ebe40.h"

typedef struct float2 float2;
int nox_xxx_netSendPointFx_522FF0(char code, float2* position);
*/
import "C"

import (
	"unsafe"
)

//export sub_4EBE40
func sub_4EBE40(
	source, target *C.nox_object_t,
	collision *C.float,
) {
	soulGateCollideCall4EBE40(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
