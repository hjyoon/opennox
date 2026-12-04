package legacy

/*
#include "GAME1.h"
*/
import "C"

//export sub_4181F0
func sub_4181F0(resetTeams C.int) {
	TeamAutoAssign4181F0(resetTeams != 0)
}

func AutoAssignPlayersToTeams_4181F0(resetTeams int) {
	TeamAutoAssign4181F0(resetTeams != 0)
}
