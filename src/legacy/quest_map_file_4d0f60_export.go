package legacy

/*
#include "GAME3_2.h"
*/
import "C"

import "unsafe"

func questMapFileCEntry4D0F60() unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_getQuestMapFile_4D0F60())
}

//export nox_xxx_getQuestMapFile_4D0F60
func nox_xxx_getQuestMapFile_4D0F60() *C.char {
	return (*C.char)(questMapFileCall4D0F60())
}
