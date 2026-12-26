package legacy

import (
	"github.com/opennox/libs/object"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_teamAssignFlags_418640() { AssignChatTeamFlagsInWorld_418640(GetServer().S()) }

func AssignChatTeamFlagsInWorld_418640(world *server.Server) { assignTeamFlags(world, false) }

func assignTeamFlags(world *server.Server, rename bool) {
	for flag := world.Objs.First(); flag != nil; flag = flag.Next() {
		if !flag.Class().Has(object.ClassFlag) {
			continue
		}
		team := world.Teams.ByID(flag.TeamVal.ID)
		if team == nil {
			continue
		}
		index := server.TeamMaterialObjectIndex4ECBD0(flag)
		if rename {
			if title := alloc.InternCString16(world.Teams.TeamTitle(server.TeamColor(index))); title != nil {
				team.SetNameUTF16(title, 1)
			}
			team.ColorInd = server.TeamColor(index)
			sendTeamDescriptor_4184D0(team)
		} else {
			team.ColorInd = server.TeamColor(index)
		}
		team.ChatSpawnFlag = flag
	}
}

func Nox_xxx_wndGuiTeamCreate_4185B0() {
	world := GetServer().S()
	noxflags.SetGamePlay(noxflags.GameplayUseTeams)
	world.Teams.Create(0)
	world.Teams.Create(0)
	assignTeamFlags(world, true)
}

func Nox_xxx_toggleAllTeamFlags_418690(on int) {
	ToggleChatTeamFlagsInWorld_418690(GetServer().S(), on)
}

func ToggleChatTeamFlagsInWorld_418690(world *server.Server, on int) {
	for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
		if flag := team.ChatSpawnFlag; flag != nil {
			if on != 0 {
				objectSetOnInWorld4E75B0(flag, world)
			} else {
				objectSetOffInWorld4E7600(flag, world)
			}
		}
	}
}

func teamWithFewestPlayers4189D0() *server.Team {
	world := GetServer().S()
	minimum := 32
	var selected *server.Team
	for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
		count := countTeamPlayers418BC0(world, team)
		if count < minimum {
			minimum = count
			selected = team
		}
	}
	return selected
}

func teamWithoutPrivateID_418A10() *server.Team {
	world := GetServer().S()
	for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
		if team.PrivateTeamID() == 0 {
			return team
		}
	}
	return world.Teams.Create(0)
}

func AssignPlayerTeam_4DF3C0(player *server.Player) {
	if player == nil || player.PlayerUnit == nil {
		return
	}
	unit := player.PlayerUnit
	world := GetServer().S()
	settings := PublishedServerSettings_416640()
	if privateChatTeamsEnabled_40A740() == 0 && !noxflags.HasGame(noxflags.GameClanLadder) {
		if world.Teams.Count() != 0 {
			if team := teamWithFewestPlayers4189D0(); team != nil && !unit.TeamVal.Has() {
				Nox_xxx_createAtImpl_4191D0(team.ID(), &unit.TeamVal, 1, int(unit.NetCode), 1)
			}
		}
		return
	}
	if player.PrivateTeamID == 0 {
		return
	}

	team := world.Teams.ByPrivateTeamID_418AE0(int(int32(player.PrivateTeamID)))
	if team == nil {
		maximum := settings.PrivateTeamLimit
		objective := noxflags.GameModeCTF | noxflags.GameModeFlagBall
		if noxflags.HasGame(objective) ||
			noxflags.HasGame(noxflags.GameModeKOTR) && noxflags.HasGamePlay(noxflags.GameplayUseTeams) {
			maximum = min(maximum, 2)
		}
		if registeredTeamCount_417DE0() >= maximum ||
			noxflags.HasGame(objective) && int32(registeredTeamCount_417DE0()) >= mapFlagObjectCount_417DC0() {
			return
		}
		record := teamWithoutPrivateID_418A10()
		if record == nil {
			return
		}
		record.SetNameUTF16(&player.PrivateTeamName[0], 0)
		record.SetPrivateTeamID(uint32(player.PrivateTeamID))
		team = record
		sendTeamDescriptor_4184D0(team)
	}
	if unit.TeamVal.Has() {
		ChangeTeamMembership_4196D0(unit.TeamVal.C(), team.C(), int(unit.NetCode), 0)
	} else {
		Nox_xxx_createAtImpl_4191D0(team.ID(), &unit.TeamVal, 1, int(unit.NetCode), 0)
	}
}
