package legacy

/*
#include "GAME2.h"
#include "GAME2_1.h"
#include "client__gui__guibook.h"

*/
import "C"

//export sub_460EB0
func sub_460EB0(spellID C.int, flashCount C.char) {
	setClientSpellFlash_460EB0(int32(spellID), byte(flashCount))
}

//export sub_461090
func sub_461090(id, availability C.int) *C.char {
	return (*C.char)(setClientAbilityAvailability(int32(id), int32(availability)))
}

//export sub_4610D0
func sub_4610D0(index C.uchar) *C.char {
	return (*C.char)(resetClientAbilityAvailability(byte(index)))
}

//export sub_461120
func sub_461120(id, active C.int) *C.char {
	return (*C.char)(setClientAbilityActive(int32(id), int32(active)))
}

//export sub_461160
func sub_461160(id C.int) C.int {
	return C.int(bool2int(clientAbilityActive(uint32(id))))
}

//export sub_4611B0
func sub_4611B0() C.int { return C.int(sendPendingQuickbarAbility_4611B0()) }

//export nox_xxx_netAbilityRewardCli_4611E0
func nox_xxx_netAbilityRewardCli_4611E0(id, value C.int, source *C.char) {
	clientAbilityReward(int32(id), int32(value), source != nil)
}
