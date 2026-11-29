package legacy

/*
#include "player_update_score_54d980.h"
*/
import "C"

//export nox_player_update_score_native_call_54D980
func nox_player_update_score_native_call_54D980(victim, killer, assist *nox_object_t, tracking C.uint32_t) {
	nox_server_player_update_score_native_54D980(victim, killer, assist, tracking)
}

//export nox_server_player_update_score_native_54D980
func nox_server_player_update_score_native_54D980(victim, killer, assist *nox_object_t, tracking C.uint32_t) {
	Nox_xxx_playerUpdateScoreNative54D980(asObjectS(victim), asObjectS(killer), asObjectS(assist), uint32(tracking))
}
