package legacy

/*
#include "GAME3_2.h"
*/
import "C"

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_netSendDMWinner_4D8B90
func nox_xxx_netSendDMWinner_4D8B90(winner *nox_object_t, roundEndCause C.char) C.intptr_t {
	return C.intptr_t(sendPlayerWinnerReport_4D8B90(nil, asObjectS(winner), uint8(roundEndCause)))
}

//export nox_xxx_netSendDMTeamWinner_4D8BF0
func nox_xxx_netSendDMTeamWinner_4D8BF0(winningTeam *nox_team_t, roundEndCause C.char) C.int {
	return C.int(sendTeamWinnerReport(nil, netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER, asTeam(winningTeam), uint8(roundEndCause), 0))
}

//export nox_xxx_netFlagballWinner_4D8C40
func nox_xxx_netFlagballWinner_4D8C40(winningTeam *nox_team_t) C.int {
	return C.int(sendTeamWinnerReport(nil, netmsg.MSG_REPORT_FLAG_BALL_WINNER, asTeam(winningTeam), server.MatchWinnerByScore, 0))
}

//export nox_xxx_netFlagWinner_4D8C40_4D8C80
func nox_xxx_netFlagWinner_4D8C40_4D8C80(winningTeam *nox_team_t, roundEndCause C.char) C.int {
	return C.int(sendTeamWinnerReport(nil, netmsg.MSG_REPORT_FLAG_WINNER, asTeam(winningTeam), uint8(roundEndCause), server.FlagWinnerNoTeamID))
}
