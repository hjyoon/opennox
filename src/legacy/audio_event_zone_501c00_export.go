package legacy

/*
#include "audio_event_zone_501c00.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func audioEventZoneExportCall501C00(position *types.Pointf, object *server.Object) uint8 {
	return uint8(C.sub_501C00(
		(*C.float)(unsafe.Pointer(position)),
		(*C.nox_object_t)(asObjectC(object)),
	))
}

//export sub_501C00
func sub_501C00(position *C.float, object *C.nox_object_t) C.uint8_t {
	return C.uint8_t(audioEventZoneCall501C00(
		(*types.Pointf)(unsafe.Pointer(position)),
		asObjectS((*nox_object_t)(object)),
	))
}
