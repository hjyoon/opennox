package legacy

/*
#include "GAME3_2.h"
*/
import "C"

var (
	_ [legacyProtocolVersion - uint32(C.NOX_CLIENT_VERS_CODE)]struct{}
	_ [uint32(C.NOX_CLIENT_VERS_CODE) - legacyProtocolVersion]struct{}
)

//export nox_xxx_mapFindCrown_4CFC30
func nox_xxx_mapFindCrown_4CFC30() {
	RemoveMapCrowns_4CFC30()
}

//export sub_4CFDF0
func sub_4CFDF0(value C.int) C.int {
	SetQuestDefaultItemFlags_4CFDF0(int(value))
	return value
}

//export sub_4CFE00
func sub_4CFE00() C.int { return C.int(questDefaultItemFlags_4CFE00()) }

//export sub_4D15C0
func sub_4D15C0() { ResetServerSessionLatch_4D15C0() }

//export nox_xxx_scavengerTreasureMax_4D1600
func nox_xxx_scavengerTreasureMax_4D1600() C.int {
	return C.int(ScavengerTreasureGoal_4D1600())
}

//export sub_4D1610
func sub_4D1610() { ResetScavengerTreasureGoal_4D1610() }

//export nox_xxx_servResetPlayers_4D23C0
func nox_xxx_servResetPlayers_4D23C0() C.int { return C.int(ResetPlayersAtRoundExit_4D23C0()) }

//export nox_xxx_netGameSettings_4DEF00
func nox_xxx_netGameSettings_4DEF00() C.int { return C.int(BroadcastGameSettings_4DEF00()) }
