package legacy

/*
#include "player_handle_kotr_death_54dc40.h"
#include "GAME3_3.h"
*/
import "C"

//export nox_player_handle_kotr_death_native_call_54DC40
func nox_player_handle_kotr_death_native_call_54DC40(victim, killer *nox_object_t) {
	nox_server_player_handle_kotr_death_native_54DC40(victim, killer)
}

//export nox_server_player_handle_kotr_death_native_54DC40
func nox_server_player_handle_kotr_death_native_54DC40(victim, killer *nox_object_t) {
	Nox_xxx_playerHandleKotrDeathNative54DC40(asObjectS(victim), asObjectS(killer))
}
