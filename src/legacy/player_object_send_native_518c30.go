package legacy

/*
#include "defs.h"
#include "GAME1_1.h"
*/
import "C"

//export nox_xxx_netPlayerObjSend_518C30
func nox_xxx_netPlayerObjSend_518C30(recipientUnit, reportedUnit *C.nox_object_t, useUpdateStream, reportHealthDelta C.int) C.int {
	return C.int(NetPlayerObjectSend518C30(asObjectS(recipientUnit), asObjectS(reportedUnit), int32(useUpdateStream), int32(reportHealthDelta)))
}
