package legacy

/*
#include "GAME5_2.h"
#include "cgo_const.h"
*/
import "C"

import (
	"github.com/opennox/libs/ifs"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

//export sub_57A1B0
func sub_57A1B0(mode C.short) *C.char {
	name := mapRuleModeName57A1B0(noxflags.GameFlag(uint16(mode)))
	if name == "" {
		return nil
	}
	return internCStr(name)
}

//export sub_57AE30
func sub_57AE30(name *C.nox_cgo_const_char) C.int {
	return C.int(mapRuleModeByName(GoString((*C.char)(name))))
}

//export sub_57A9F0
func sub_57A9F0(mapName, filename *C.nox_cgo_const_char) C.int {
	path := "maps\\" + GoString((*C.char)(mapName)) + "\\" + GoString((*C.char)(filename))
	// The OpenNox filesystem API reports successful removal as true.
	return C.int(bool2int(ifs.Remove(path) == nil))
}
