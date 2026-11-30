package legacy

/*
#include "defs.h"
#include "GAME4_1.h"
*/
import "C"

//export nox_xxx_netSendPhantomPlrMb_5187E0
func nox_xxx_netSendPhantomPlrMb_5187E0(index C.int, unit *C.nox_object_t) C.int {
	return C.int(NetSendPhantomObject5187E0(int32(index), asObjectS(unit)))
}

//export nox_xxx_netSendSimpleObj_5188A0
func nox_xxx_netSendSimpleObj_5188A0(index C.int, unit *C.nox_object_t) C.int {
	return C.int(NetSendSimpleObject5188A0(int32(index), asObjectS(unit)))
}
