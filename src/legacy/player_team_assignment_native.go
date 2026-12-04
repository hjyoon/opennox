package legacy

/*
#include "GAME3_2.h"
*/
import "C"

//export sub_4DF3C0
func sub_4DF3C0(player *nox_playerInfo) {
	AssignPlayerTeam_4DF3C0(asPlayerS(player))
}
