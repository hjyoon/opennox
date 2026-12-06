package legacy

/*
#include "GAME2_3.h"
*/
import "C"

//export sub_4947E0
func sub_4947E0(winner *nox_playerInfo) { adjustPlayerStandingsForWinner_4947E0(asPlayerS(winner)) }

//export sub_4948B0
func sub_4948B0(winner *nox_team_t) { adjustTeamStandingsForWinner_4948B0(asTeam(winner)) }
