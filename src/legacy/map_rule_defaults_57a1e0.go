package legacy

/*
#include "GAME5_2.h"
#include "cgo_const.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export sub_57A1E0
func sub_57A1E0(settingsData *C.int, userRuleFilename *C.nox_cgo_const_char, notes *C.int, sources C.char, gameFlags C.short) C.char {
	settings := (*server.GameSettingsRecord)(unsafe.Pointer(settingsData))
	filename := (*byte)(unsafe.Pointer(userRuleFilename))
	noteList := (*intrusiveListNode425760)(unsafe.Pointer(notes))
	return C.char(loadMapRuleDefaults_57A1E0(settings, filename, noteList, uint8(sources), uint16(gameFlags)))
}
