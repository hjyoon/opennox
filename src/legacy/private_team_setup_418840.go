package legacy

/*
#include "GAME1_1.h"
*/
import "C"

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func privateTeamSetupSkipLocal418840(player *server.Player) bool {
	return player.NetCodeVal == clientPlayerNetCode && noxflags.HasEngine(noxflags.EngineNoRendering)
}

//export nox_xxx_unused_418840
func nox_xxx_unused_418840() C.int {
	settings := PublishedServerSettings_416640()
	activeSettings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
	outer := GetServer()
	outer.TeamsRemoveActive(true)
	activeSettings.GameFlags = (activeSettings.GameFlags & 0x3fff) | 0x8000

	world := outer.S()
	created := 0
	for record := privatePlayerRecords4259C0.firstPrivateTeamRecord_425A50(); record != nil && created < int(settings.PrivateTeamLimit); record = privatePlayerRecordNext425A60(record) {
		team := world.Teams.Create(0)
		record.team = team.C()
		if team == nil {
			continue
		}
		// Copy the original UTF-16 units, including the record's adjacent ID
		// cells if all ten name slots are occupied.
		sub_418800((*C.wchar2_t)(team.C()), (*C.wchar2_t)(unsafe.Pointer(&record.name[0])), 0)
		sub_418830((*nox_team_t)(record.team), C.int(record.id))
		sendTeamDescriptor_4184D0((*server.Team)(record.team))
		created++

		for unit := world.Players.FirstUnit(); unit != nil; unit = world.NextPlayerUnit4DA7F0(unit) {
			player := (*server.PlayerUpdateData)(unit.UpdateData).Player
			if privateTeamSetupSkipLocal418840(player) || (player.StatusFlags&1 != 0 && player.StatusFlags&0x20 == 0) {
				continue
			}
			if player.PrivateTeamID != 0 && player.PrivateTeamID == uint32(record.id) {
				id := (*server.Team)(record.team).ID()
				world.TeamCreateAtImpl4191D0(id, &unit.TeamVal, 1, unit.NetCode, 0, teamCreateAtRuntimeNative4191D0(world, nil))
			}
		}
	}

	for unit := world.Players.FirstUnit(); unit != nil; unit = world.NextPlayerUnit4DA7F0(unit) {
		if unit.TeamVal.Has() {
			continue
		}
		player := (*server.PlayerUpdateData)(unit.UpdateData).Player
		if !privateTeamSetupSkipLocal418840(player) && player.StatusFlags&1 == 0 {
			EnterObserverMode_4E6860(player, 0, 0)
		}
	}
	noxflags.SetGamePlay(noxflags.GameplayUseTeams)
	// GAME.EXE leaves the argument of 417D50 in EAX at return.
	return C.int(noxflags.GameplayUseTeams)
}
