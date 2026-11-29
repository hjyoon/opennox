package legacy

/*
#include "audio_event_collide_4eaad0.h"
*/
import "C"

import (
	"unsafe"
)

//export sub_4EAAD0
func sub_4EAAD0(source, target *C.nox_object_t, collision *C.float) {
	audioEventCollideCall4EAAD0(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		unsafe.Pointer(collision),
	)
}
