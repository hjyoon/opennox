package legacy

/*
#include "cgo_const.h"
#include "client__gui__servopts__guiserv.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func serverOptionMapNameFromRow(text *C.wchar2_t) string {
	return readServerOptionMapName_458485((*uint16)(unsafe.Pointer(text)))
}

//export nox_client_guiserv_updateMapList_458230
func nox_client_guiserv_updateMapList_458230(mode C.int, current *C.char, apply C.bool) {
	rebuildServerOptionMapList_458230(int32(mode), (*byte)(unsafe.Pointer(current)), bool(apply))
}

//export sub_459880
func sub_459880(data *C.char) C.int {
	return C.int(applyServerOptionLabels_459880((*server.GameSettingsRecord)(unsafe.Pointer(data))))
}
