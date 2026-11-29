package legacy

/*
#include "GAME3_2.h"
*/
import "C"

import "github.com/opennox/libs/noxnet/netmsg"

//export nox_xxx_netSendDMWinner_4D8B90
func nox_xxx_netSendDMWinner_4D8B90(raw *nox_object_t, arg C.char) C.intptr_t {
	return C.intptr_t(sendPlayerWinnerReport(asObjectS(raw), uint8(arg)))
}

//export nox_xxx_netSendDMTeamWinner_4D8BF0
func nox_xxx_netSendDMTeamWinner_4D8BF0(team *nox_team_t, arg C.char) C.int {
	return C.int(sendTeamWinnerReport(netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER, asTeam(team), uint8(arg), 0))
}

//export nox_xxx_netFlagballWinner_4D8C40
func nox_xxx_netFlagballWinner_4D8C40(team *nox_team_t) C.int {
	return C.int(sendTeamWinnerReport(netmsg.MSG_REPORT_FLAG_BALL_WINNER, asTeam(team), 0, 0))
}

//export nox_xxx_netFlagWinner_4D8C40_4D8C80
func nox_xxx_netFlagWinner_4D8C40_4D8C80(team *nox_team_t, arg C.char) C.int {
	return C.int(sendTeamWinnerReport(netmsg.MSG_REPORT_FLAG_WINNER, asTeam(team), uint8(arg), ^uint16(0)))
}
