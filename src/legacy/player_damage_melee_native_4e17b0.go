package legacy

/*
#include "GAME3_3.h"

typedef int (*player_damage_entry)(nox_object_t*, nox_object_t*, nox_object_t*, int, int);
_Static_assert(_Generic(&nox_server_handler_PlayerDamage_4E17B0, player_damage_entry: 1, default: 0), "player damage ABI");
*/
import "C"

import "unsafe"

// Retain the same callback identity that thing.bin binds to PlayerDamage.
func playerDamageMeleeCallbackNative4E17B0() unsafe.Pointer {
	return C.nox_server_handler_PlayerDamage_4E17B0
}
