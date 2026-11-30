package legacy

/*
#include "GAME3_2.h"
#include "GAME3_3.h"
*/
import "C"

//export nox_xxx_netReportPlrStatus_4D8270
func nox_xxx_netReportPlrStatus_4D8270(obj *nox_object_t) C.int {
	return C.int(netReportPlayerStatusNative4D8270(asObjectS(obj)))
}

//export nox_xxx_unitFreeze_4E79C0
func nox_xxx_unitFreeze_4E79C0(obj *nox_object_t, source C.uint32_t) C.char {
	return C.char(unitFreezeRuntime4E79C0(asObjectS(obj), uint32(source)))
}

//export nox_xxx_unitUnFreeze_4E7A60
func nox_xxx_unitUnFreeze_4E7A60(obj *nox_object_t, force C.uint32_t) C.char {
	return C.char(unitUnfreezeRuntime4E7A60(asObjectS(obj), uint32(force)))
}
