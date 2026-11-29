package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// The roster and HUD install handlers when those controls are available.
var (
	teamRosterPrepare       func(*server.Team)
	teamRosterSetPlayerTeam func(uint32, server.TeamID)
	teamHUDSelectTeam       func(server.TeamID)
)

func updateTeamRoster(code uint32, id server.TeamID) {
	if teamRosterSetPlayerTeam != nil {
		teamRosterSetPlayerTeam(code, id)
	}
}

func selectTeamHUD(id server.TeamID) {
	if teamHUDSelectTeam != nil {
		teamHUDSelectTeam(id)
	}
}

func Nox_xxx_createAtImpl_4191D0(id server.TeamID, value *server.ObjectTeam, active, code, flags int) {
	createTeamAt4191D0(id, value, int32(active), uint32(code), int32(flags))
}

func createTeamAt4191D0(id server.TeamID, value *server.ObjectTeam, active int32, code uint32, flags int32) {
	world := GetServer().S()
	world.TeamCreateAtImpl4191D0(id, value, active, code, flags, teamCreateAtRuntimeNative4191D0(world))
}

func teamMemberJoined(team *server.Team, player *server.Player) {
	if player == nil {
		return
	}
	const source = `C:\NoxPost\src\common\System\team.c`
	key := "NewMember"
	var name *uint16
	if noxflags.HasGame(noxflags.GameModeQuest) {
		key = "GeneralPrint:PlayerJoinQuest"
	} else {
		name = team.NameUTF16()
	}
	format := loadLocalizedString(key, source)
	var text [128]uint16
	values := [...]formatValue{{text: unsafe.Pointer(&player.NameFinal[0])}, {text: unsafe.Pointer(name)}}
	formatWithArgs(&text[0], uintptr(len(text)-1), format, formatArguments{values: values[:]})
	printCenteredText445490(&text[0])
}

func teamHostAfterAttach(world *server.Server, team *server.Team, active int32, code uint32, flags int32, gameBall uint16) {
	if !noxflags.HasGame(noxflags.GameOnline) {
		return
	}
	unit := world.ObjectFromNetCode4ECCB0(code)
	player := lookupPlayerByNetCode417040(code)
	if player != nil {
		if noxflags.HasGame(noxflags.GameFlag16) {
			updateStatsPlayerByte(player, 1, 600152)
		}
		if unit != nil && unit.Class().Has(object.ClassPlayer) {
			if flags == 1 && !noxflags.HasGamePlay(noxflags.GameplayFlag2) && noxflags.HasGame(noxflags.GameModeChat) {
				if flag := (*server.Object)(team.Field_72); flag != nil {
					var position types.Pointf
					world.RandomReachablePointAroundInto4ED970(50, &flag.PosVec, &position)
					unitMovePoint4E7010(unit, &position)
				}
			}
			teamMemberJoined(team, lookupPlayerByNetCode417040(code))
		}
	}
	if active != 0 && unit != nil && (player != nil || unit.TypeInd == gameBall) {
		packet := [10]byte{byte(netmsg.MSG_TEAM_MSG), 1}
		binary.LittleEndian.PutUint32(packet[2:6], uint32(team.ID()))
		binary.LittleEndian.PutUint16(packet[6:8], uint16(code))
		binary.LittleEndian.PutUint16(packet[8:10], unit.TypeInd)
		updateTeamRoster(code, team.ID())
		world.NetSendPacketXxx1(159, packet[:], nil, 1)
	}
}

func teamCreateAtRuntimeNative4191D0(world *server.Server) server.TeamCreateAtRuntime4191D0 {
	return server.TeamCreateAtRuntime4191D0{
		ClientNetCode:   clientPlayerNetCode,
		SelectLocalTeam: selectTeamHUD,
		AfterAttach: func(team *server.Team, _ *server.ObjectTeam, active int32, code uint32, flags int32, gameBall uint16) {
			if noxflags.HasGame(noxflags.GameHost) {
				teamHostAfterAttach(world, team, active, code, flags, gameBall)
				return
			}
			if GetClient == nil || GetClient() == nil {
				return
			}
			drawable := GetClient().Cli().Objs.ByNetCodeDynamic(int(int32(code)))
			if drawable != nil && drawable.ObjClass.Has(object.ClassPlayer) {
				teamMemberJoined(team, lookupPlayerByNetCode417040(code))
			}
		},
	}
}

func Sub_40A740() int {
	return int(sub40A740Native())
}

// TeamAutoAssign4181F0 binds the native-width server implementation to the
// remaining client, network, and team reset operations in the legacy layer.
func TeamAutoAssign4181F0(resetTeams bool) {
	srv := GetServer().S()
	srv.TeamAutoAssign4181F0(resetTeams, server.TeamAutoAssignRuntime4181F0{
		ResetTeam: Sub_418D80,
		ClientNetCode: func() uint32 {
			return uint32(ClientPlayerNetCode())
		},
		NoRendering: func() bool {
			return noxflags.HasEngine(noxflags.EngineNoRendering)
		},
		PreferConfiguredTeam: func() bool {
			return Sub_40A740() != 0
		},
		Attach: func(teamID server.TeamID, value *server.ObjectTeam, active int32, netCode uint32, flags int32) {
			createTeamAt4191D0(teamID, value, active, netCode, flags)
		},
	})
}
