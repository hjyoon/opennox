package legacy

/*
#include "GAME1_2.h"
*/
import "C"

//export nox_server_mapRWObjectTOC_428B30
func nox_server_mapRWObjectTOC_428B30() C.int {
	return C.int(bool2int(ReadWriteMapObjectTypeTOC_428B30(nil, nil) == nil))
}
