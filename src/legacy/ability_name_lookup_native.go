package legacy

/*
#include "GAME1_1.h"
typedef const char nox_const_ability_name;
*/
import "C"

//export nox_xxx_abilityNameToN_424D80
func nox_xxx_abilityNameToN_424D80(name *C.nox_const_ability_name) C.int {
	if name == nil {
		return 0
	}
	return C.int(abilityIDBySaveName(GoString((*C.char)(name))))
}
