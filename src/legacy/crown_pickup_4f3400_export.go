package legacy

/*
#include "crown_pickup_4f3400.h"
*/
import "C"

//export sub_4F3400
func sub_4F3400(
	who, crown *C.nox_object_t,
	flag1, flag2 C.int32_t,
) C.uint32_t {
	s := GetServer().S()
	return C.uint32_t(crownPickupCall4F3400(
		s,
		asObjectS((*nox_object_t)(who)),
		asObjectS((*nox_object_t)(crown)),
		int32(flag1),
		int32(flag2),
	))
}
