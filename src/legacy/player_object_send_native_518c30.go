package legacy

/*
#include "defs.h"
#include "GAME1_1.h"
*/
import "C"

//export nox_xxx_netPlayerObjSend_518C30
func nox_xxx_netPlayerObjSend_518C30(recipient, unit *C.nox_object_t, stream, health C.int) C.int {
	return C.int(NetPlayerObjectSend518C30(asObjectS(recipient), asObjectS(unit), int32(stream), int32(health)))
}
