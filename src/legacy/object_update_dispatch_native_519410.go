package legacy

/*
#include "defs.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

var objectDispatchRuntimeNative519410 = func() server.ObjectDispatchNativeRuntime519410 {
	return GetServer().ObjectDispatchRuntimeNative519410()
}

func NetObjectDispatch519410(recipientUnit, worldObject *server.Object) byte {
	resultByte, _ := server.ObjectDispatchNative519410(recipientUnit, worldObject, objectDispatchRuntimeNative519410())
	return resultByte
}

//export nox_xxx_netSendObjects2Plr_519410
func nox_xxx_netSendObjects2Plr_519410(recipientUnit, worldObject *C.nox_object_t) C.char {
	return C.char(NetObjectDispatch519410(asObjectS(recipientUnit), asObjectS(worldObject)))
}
