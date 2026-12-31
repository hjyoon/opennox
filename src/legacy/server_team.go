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
			sendTeamDescriptorInWorld_4184D0(world, team)
		} else {
			team.ColorInd = server.TeamColor(index)
		}
		team.ChatSpawnFlag = flag
	}
}

func Nox_xxx_wndGuiTeamCreate_4185B0() {
	createChatTeamsInWorld_4185B0(GetServer().S())
}

func createChatTeamsInWorld_4185B0(world *server.Server) {
	if world == activeGameSettingsWorld() {
		noxflags.SetGamePlay(noxflags.GameplayUseTeams)
	} else {
		world.GameFlags.GameplayFlags_654D60 |= noxflags.GameplayUseTeams
	}
	for range 2 {
		createChatTeam(world)
	}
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

func teamWithFewestPlayers4189D0(world *server.Server) *server.Team {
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

func teamWithoutPrivateID_418A10(world *server.Server) *server.Team {
	for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
		if team.PrivateTeamID() == 0 {
			return team
		}
	}
	return createChatTeam(world)
}

func createChatTeam(world *server.Server) *server.Team {
	if usesSharedMapState(world) {
		return world.Teams.Create(0)
	}
	return world.Teams.CreateWithGameFlags(0, func() noxflags.GameFlag {
		return world.GameFlags.Flags_5D53A4
	})
}

func AssignPlayerTeam_4DF3C0(player *server.Player) {
	AssignPlayerTeamInWorld_4DF3C0(nil, player)
}

// AssignPlayerTeamInWorld_4DF3C0 assigns a public or registered team in the
// match that owns the player. The ABI entry uses the active match.
func AssignPlayerTeamInWorld_4DF3C0(world *server.Server, player *server.Player) {
	if player == nil || player.PlayerUnit == nil {
		return
	}
	unit := player.PlayerUnit
	if world == nil {
		world = GetServer().S()
	}
	settings := world.PublishedSettings_62F0D0()
	if usesSharedMapState(world) {
		settings = PublishedServerSettings_416640()
	}
	if !PrivateChatTeamsEnabledInWorld_40A740(world) && !GameFlagsInWorld_40A5B0(world).Has(noxflags.GameClanLadder) {
		if world.Teams.Count() != 0 {
			if team := teamWithFewestPlayers4189D0(world); team != nil && !unit.TeamVal.Has() {
				CreateTeamAtInWorld_4191D0(world, team.ID(), &unit.TeamVal, 1, unit.NetCode, 1)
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
		if GameFlagsInWorld_40A5B0(world).Has(objective) ||
			GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeKOTR) && GameplayFlagsInWorld_417D90(world).Has(noxflags.GameplayUseTeams) {
			maximum = min(maximum, 2)
		}
		if registeredTeamCountInWorld_417DE0(world) >= maximum ||
			GameFlagsInWorld_40A5B0(world).Has(objective) &&
				int32(registeredTeamCountInWorld_417DE0(world)) >= mapFlagObjectCountInWorld_417DC0(world) {
			return
		}
		record := teamWithoutPrivateID_418A10(world)
		if record == nil {
			return
		}
		record.SetNameUTF16(&player.PrivateTeamName[0], 0)
		record.SetPrivateTeamID(uint32(player.PrivateTeamID))
		team = record
		sendTeamDescriptorInWorld_4184D0(world, team)
	}
	if unit.TeamVal.Has() {
		ChangeTeamMembershipInWorld_4196D0(world, &unit.TeamVal, team, unit.NetCode, 0)
	} else {
		CreateTeamAtInWorld_4191D0(world, team.ID(), &unit.TeamVal, 1, unit.NetCode, 0)
	}
}
