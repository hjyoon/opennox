package legacy

/*
#include "GAME3_3.h"
*/
import "C"

//export sub_4E3CA0
func sub_4E3CA0() C.double { return C.double(questParameterFloat(questDifficulty)) }

//export sub_4E3CB0
func sub_4E3CB0(value C.float) C.int {
	return C.int(storeQuestDifficulty_4E3CB0(float32(value)))
}

//export nox_game_getQuestStage_4E3CC0
func nox_game_getQuestStage_4E3CC0() C.int {
	return C.int(questStageNative4E3CC0())
}

//export nox_game_setQuestStage_4E3CD0
func nox_game_setQuestStage_4E3CD0(stage C.int) {
	setQuestStageNative4E3CD0(int32(stage))
}

//export sub_4E3D50
func sub_4E3D50() C.int { return C.int(questDifficultyNative4E3D50()) }

//export sub_4E4080
func sub_4E4080(value C.float) { setQuestDamageScale_4E4080(float32(value)) }

//export sub_4E40B0
func sub_4E40B0() C.double { return C.double(questParameterFloat(questDamageScale)) }

//export sub_4E40C0
func sub_4E40C0(value C.float) { setQuestHealthScale_4E40C0(float32(value)) }

//export sub_4E40F0
func sub_4E40F0() C.double { return C.double(questParameterFloat(questHealthScale)) }

//export sub_4E4DC0
func sub_4E4DC0() { SeedLegacyRandom_4E4DC0() }

//export sub_4E4DD0
func sub_4E4DD0() { SeedLegacyRandom_4E4DD0() }

//export nox_xxx_noop_4E5AB0
func nox_xxx_noop_4E5AB0(_ C.nox_important_payload_t) {}

//export sub_4E5AC0
func sub_4E5AC0() { SeedLegacyRandom_4E5AC0() }
