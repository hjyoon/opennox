package legacy

/*
#include "GAME4_1.h"
*/
import "C"

import "github.com/opennox/opennox/v1/common/memmap"

//export sub_518770
func sub_518770() C.int { return C.int(LoadMapHazardTypes_518770()) }

//export nox_xxx_getQuestStage_51A930
func nox_xxx_getQuestStage_51A930() C.int {
	return C.int(questGeneratorGroupWord_51A930())
}

//export sub_51A940
func sub_51A940(value C.int) C.int {
	setQuestThemeMinions_51A940(int32(value))
	return value
}

//export sub_51A950
func sub_51A950() C.int {
	return C.int(memmap.Uint32(0x5D4594, questMinionsEnabledOffset_81B844))
}
