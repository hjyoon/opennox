package legacy

/*
#include "damage_predicates_raw_4e1400.h"
*/
import "C"

import "unsafe"

//export sub_4E1400
func sub_4E1400(source, weapon *C.nox_object_t) C.int32_t {
	return C.int32_t(damagePredicateRawAttackNative4E1400(unsafe.Pointer(source), unsafe.Pointer(weapon)))
}

//export sub_4E1470
func sub_4E1470(weapon *C.nox_object_t) C.int32_t {
	return C.int32_t(damagePredicateRawFriendlyNative4E1470(unsafe.Pointer(weapon)))
}
