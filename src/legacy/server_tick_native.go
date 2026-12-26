package legacy

/*
#include "server__system__server.h"
#include "common__system__team.h"
#include "cgo_const.h"
#include "noxstring.h"
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_getSomeMapName_4D0CF0
func nox_xxx_getSomeMapName_4D0CF0() *C.char {
	return (*C.char)(unsafe.Pointer(nextMapCycleEntry_4D0CF0(activeGameSettingsWorld())))
}

//export sub_4D10F0
func sub_4D10F0(name *C.char) {
	recordQuestMapUse((*byte)(unsafe.Pointer(name)))
}

//export sub_4D2160
func sub_4D2160() { AssignUnheldTeamCrowns_4D2160() }

//export sub_4D22B0
func sub_4D22B0() { ResetPlayersForMapChange_4D22B0() }

//export sub_4E4170
func sub_4E4170() {
	RefreshQuestDifficulty_4E4170()
}

//export sub_500510
func sub_500510(name *C.nox_cgo_const_char) {
	if name != nil {
		SetQuestJournalMapName_500510(GoString((*C.char)(name)))
	}
}

//export sub_51A920
func sub_51A920(value C.int) C.int {
	SetQuestGeneratorGroup_51A920(int(value))
	return value
}

//export nox_xxx_updateUnits_51B100_D
func nox_xxx_updateUnits_51B100_D() { UpdateSecretWallMotion_51B5D8(nil) }
