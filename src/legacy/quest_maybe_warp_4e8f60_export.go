package legacy

/*
#include "GAME3_3.h"
*/
import "C"

//export nox_server_questMaybeWarp_4E8F60
func nox_server_questMaybeWarp_4E8F60() C.int { return C.int(questMaybeWarp4E8F60(GetServer().S())) }
