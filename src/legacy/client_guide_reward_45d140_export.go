package legacy

/*
#include <stdint.h>

#include "GAME2.h"

*/
import "C"

func clientGuideRewardExportCall45D140(guide, notify int32) {
	C.nox_xxx_netGuideRewardCli_45D140(C.int(guide), C.int(notify))
}

//export nox_xxx_netGuideRewardCli_45D140
func nox_xxx_netGuideRewardCli_45D140(guide, notify C.int) {
	clientGuideRewardCall45D140(int32(guide), int32(notify))
}
