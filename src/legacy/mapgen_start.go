package legacy

/*
#include "GAME3_2.h"
*/
import "C"

import "github.com/opennox/libs/ifs"

//export nox_xxx_mapGenStart_4D4320
func nox_xxx_mapGenStart_4D4320() C.int {
	services := mapgenServerEntryServices{
		resetMap:      func() { Nox_xxx_mapSwitchLevel_4D12E0(true) },
		makeDirectory: ifs.Mkdir,
		saveMap:       Nox_xxx_mapSaveMap_51E010,
	}
	return C.int(generateServerMap_4D4320(generateMapAttempt_4D44E0, nil, services))
}

//export nox_xxx_mapGenStartAlt_4D5F30
func nox_xxx_mapGenStartAlt_4D5F30() C.int {
	return C.int(generateMapInMemory_4D5F30(generateMapAttempt_4D44E0))
}
