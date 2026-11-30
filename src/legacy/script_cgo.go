package legacy

/*
#include "defs.h"
#include "server__script__script.h"
*/
import "C"

//export nox_script_event_playerLeave
func nox_script_event_playerLeave(pl *nox_playerInfo) {
	GetServer().Nox_script_event_playerLeave(asPlayerS(pl))
}
