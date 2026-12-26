package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	ballPickupDeniedMessageFrameOffset_75329C = 0x75329C - 0x5D4594 // GAME.EXE 004EBA46 reads it and 004EBA69 stores the last message frame.
	gameBallPlayerDamageTypeCacheOffset4E1230 = uintptr(1563316)
)

func ballCollideRuntime4EBA00(s *server.Server) server.BallCollideRuntime4EBA00 {
	return server.BallCollideRuntime4EBA00{
		TeamMemberCount: func(team *server.Team) int32 {
			return countActiveTeamPlayers_418BC0(s, team)
		},
		LoadDeniedMessageFrame: func() uint32 {
			return *memmap.PtrUint32(0x5D4594, ballPickupDeniedMessageFrameOffset_75329C)
		},
		StoreDeniedMessageFrame: func(frame uint32) {
			*memmap.PtrUint32(0x5D4594, ballPickupDeniedMessageFrameOffset_75329C) = frame
		},
		ChangeTeam: changeTeamMembership_4196D0,
		CreateTeam: createTeamAt4191D0,
		BallStatus: gameBallStatusPublisher_4E8290(s),
		BuffPurge:  flagPickupBuffPurgeRuntime4EA7A0(s),
	}
}

func gameBallPlayerDamageRuntime4E1230(s *server.Server) server.GameBallPlayerDamageRuntime4E1230 {
	teamServices := ballCollideRuntime4EBA00(s)
	return server.GameBallPlayerDamageRuntime4E1230{
		LoadTypeCache: func() uint32 {
			return *memmap.PtrUint32(0x5D4594, gameBallPlayerDamageTypeCacheOffset4E1230)
		},
		StoreTypeCache: func(value uint32) {
			*memmap.PtrUint32(0x5D4594, gameBallPlayerDamageTypeCacheOffset4E1230) = value
		},
		ApplyForce: GetServer().ApplyForce,
		ChangeTeam: teamServices.ChangeTeam,
		CreateTeam: teamServices.CreateTeam,
	}
}

// GAME.EXE 00418BC0 (PE32 file offset 0x18BC0) counts active players on the specified team.
func countActiveTeamPlayers_418BC0(s *server.Server, team *server.Team) int32 {
	if team == nil {
		return 0
	}
	var count int32
	for player := s.Players.First(); player != nil; player = s.Players.Next(player) {
		unit := player.PlayerUnit
		if s.ObjectByNetCode != nil {
			unit = s.ObjectByNetCode(player.NetCode())
		}
		if unit != nil && unit.TeamVal.ID == team.ID() {
			count++
		}
	}
	return count
}
