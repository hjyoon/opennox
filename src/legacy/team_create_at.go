package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func updateTeamRoster(code uint32, id server.TeamID) {
	colorServerRosterPlayer_4571A0(code, uint32(id))
}

func selectTeamHUD(id server.TeamID) {
	if serverWindows.ctfHUD != nil {
		setObjectiveHUDTeam455E70(byte(id))
	}
}

func Nox_xxx_createAtImpl_4191D0(id server.TeamID, value *server.ObjectTeam, active, code, flags int) {
	createTeamAt4191D0(id, value, int32(active), uint32(code), int32(flags))
}

func createTeamAt4191D0(id server.TeamID, value *server.ObjectTeam, active int32, code uint32, flags int32) {
	CreateTeamAtInWorld_4191D0(GetServer().S(), id, value, active, code, flags)
}

// CreateTeamAtInWorld_4191D0 attaches a member to a team in the specified world.
func CreateTeamAtInWorld_4191D0(world *server.Server, id server.TeamID, value *server.ObjectTeam, active int32, code uint32, flags int32) {
	world.TeamCreateAtImpl4191D0(id, value, active, code, flags, teamCreateAtRuntimeNative4191D0(world, nil))
}

func teamMemberJoined(world *server.Server, team *server.Team, player *server.Player) {
	if player == nil || !usesSharedMapState(world) {
		return
	}
	const source = `C:\NoxPost\src\common\System\team.c`
	var text [128]uint16
	if noxflags.HasGame(noxflags.GameModeQuest) {
		format := world.OriginalLocalizedText_40F1D0("GeneralPrint:PlayerJoinQuest", source)
		FormatWideStringNotice_40202F(text[:], format, player.NameFinal[:])
	} else {
		format := world.OriginalLocalizedText_40F1D0("NewMember", source)
		teamName := team.NameCodeUnits()
		FormatWideStringNotice_40202F(text[:], format, player.NameFinal[:], teamName[:])
	}
	printCenteredText445490(&text[0])
}

func teamHostAfterAttach(world *server.Server, team *server.Team, active int32, code uint32, flags int32, gameBall uint16) {
	if !GameFlagsInWorld_40A5B0(world).Has(noxflags.GameOnline) {
		return
	}
	unit := world.ObjectFromNetCode4ECCB0(code)
	player := world.Players.ByNetCode_417040(code)
	if player != nil {
		if usesSharedMapState(world) && GameFlagsInWorld_40A5B0(world).Has(noxflags.GameClanLadder) {
			updateStatsPlayerByte(player, 1, 600152)
		}
		if unit != nil && unit.Class().Has(object.ClassPlayer) {
			if flags == 1 && !GameplayFlagsInWorld_417D90(world).Has(noxflags.GameplayAutoAssignTeams) &&
				GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeChat) {
				if flag := team.ChatSpawnFlag; flag != nil {
					var position types.Pointf
					world.RandomReachablePointAroundInto4ED970(50, &flag.WorldPosition, &position)
					unitMovePoint4E7010(unit, &position)
				}
			}
			teamMemberJoined(world, team, world.Players.ByNetCode_417040(code))
		}
	}
	if active != 0 && unit != nil && (player != nil || unit.TypeInd == gameBall) {
		packet := encodeTeamMemberAnnouncement_4198A0(team.ID(), uint16(code), unit.TypeInd)
		if usesSharedMapState(world) {
			updateTeamRoster(code, team.ID())
		}
		world.QueueSequencedImportantPacket_4E5390(server.ImportantExcludeRecipient|server.HostPlayerIndex, packet[:], nil, 1)
	}
}

func teamCreateAtRuntimeNative4191D0(world *server.Server, receiving *client.Client) server.TeamCreateAtRuntime4191D0 {
	var selectLocalTeam func(server.TeamID)
	if usesSharedMapState(world) {
		selectLocalTeam = selectTeamHUD
	}
	return server.TeamCreateAtRuntime4191D0{
		ClientNetCode:   teamClientNetCodeInWorld(world),
		SelectLocalTeam: selectLocalTeam,
		AfterAttach: func(team *server.Team, _ *server.ObjectTeam, active int32, code uint32, flags int32, gameBall uint16) {
			if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameHost) {
				teamHostAfterAttach(world, team, active, code, flags, gameBall)
				return
			}
			front := receiving
			if front == nil && usesSharedMapState(world) && GetClient != nil {
				if activeClient := GetClient(); activeClient != nil {
					front = activeClient.Cli()
				}
			}
			if front == nil {
				return
			}
			drawable := front.Objs.ByNetCodeDynamic(int(int32(code)))
			if drawable != nil && drawable.ObjClass.Has(object.ClassPlayer) {
				teamMemberJoined(world, team, world.Players.ByNetCode_417040(code))
			}
		},
	}
}

func teamClientNetCodeInWorld(world *server.Server) uint32 {
	if usesSharedMapState(world) {
		return clientPlayerNetCode
	}
	return world.Players.ByIndRaw(server.HostPlayerIndex).NetCodeVal
}

// PrivateChatTeamsEnabled_40A740 selects registered private teams for Chat mode.
func PrivateChatTeamsEnabled_40A740() int {
	return int(privateChatTeamsEnabled_40A740())
}

// PrivateChatTeamsEnabledInWorld_40A740 reads the selected settings for this match.
func PrivateChatTeamsEnabledInWorld_40A740(world *server.Server) bool {
	if usesSharedMapState(world) {
		return privateChatTeamsEnabled_40A740() != 0
	}
	settings := ActiveGameSettingsRecordInWorld_4165B0(world)
	return GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeChat) && settings.GameFlags&0x8000 != 0
}

// TeamAutoAssign4181F0 binds the native-width server implementation to the
// remaining client, network, and team reset operations in the legacy layer.
func TeamAutoAssign4181F0(resetTeams bool) {
	TeamAutoAssignInWorld_4181F0(GetServer().S(), resetTeams)
}

// TeamAutoAssignInWorld_4181F0 resets and assigns players in the supplied world.
func TeamAutoAssignInWorld_4181F0(world *server.Server, resetTeams bool) {
	world.TeamAutoAssign4181F0(resetTeams, server.TeamAutoAssignRuntime4181F0{
		ResetTeam: func(team *server.Team) {
			clearTeamPlayerMembershipsInWorld_418D80(world, team)
		},
		ClientNetCode: func() uint32 {
			return teamClientNetCodeInWorld(world)
		},
		NoRendering: func() bool {
			return noxflags.HasEngine(noxflags.EngineNoRendering)
		},
		PreferConfiguredTeam: func() bool {
			return PrivateChatTeamsEnabledInWorld_40A740(world)
		},
		TeamPlayerCount: func(team *server.Team) int {
			// GAME.EXE 004189E3 counts roster players in 00418BC0.
			return countTeamPlayers418BC0(world, team)
		},
		Attach: func(teamID server.TeamID, value *server.ObjectTeam, active int32, netCode uint32, flags int32) {
			CreateTeamAtInWorld_4191D0(world, teamID, value, active, netCode, flags)
		},
	})
}
