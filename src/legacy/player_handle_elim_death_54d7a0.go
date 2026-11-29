package legacy

/*
#include "player_handle_elim_death_54d7a0.h"
*/
import "C"

//export nox_player_handle_elim_death_native_call_54D7A0
func nox_player_handle_elim_death_native_call_54D7A0(victim, killer *nox_object_t) {
	nox_server_player_handle_elim_death_native_54D7A0(victim, killer)
}

//export nox_server_player_handle_elim_death_native_54D7A0
func nox_server_player_handle_elim_death_native_54D7A0(victim, killer *nox_object_t) {
	Nox_xxx_playerHandleElimDeathNative54D7A0(asObjectS(victim), asObjectS(killer))
}
