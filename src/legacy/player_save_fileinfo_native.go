package legacy

/*
#include "GAME1_1.h"
*/
import "C"

import "github.com/opennox/opennox/v1/internal/cryptfile"

//export nox_xxx_parseFileInfoData_41C3B0
func nox_xxx_parseFileInfoData_41C3B0(_ C.int) C.int {
	return C.int(bool2int(Nox_xxx_parseFileInfoData_41C3B0(cryptfile.Global()) == nil))
}
