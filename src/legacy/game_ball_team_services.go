package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	ballCollideFeedbackFrameOffset4EBA00      = uintptr(1568008)
	gameBallPlayerDamageTypeCacheOffset4E1230 = uintptr(1563316)
)

func ballCollideRuntime4EBA00(s *server.Server) server.BallCollideRuntime4EBA00 {
	return server.BallCollideRuntime4EBA00{
		TeamMemberCount: func(team *server.Team) int32 {
			return flagPickupTeamEligible418BC0(s, team)
		},
		LoadFeedbackFrame: func() uint32 {
			return *memmap.PtrUint32(0x5D4594, ballCollideFeedbackFrameOffset4EBA00)
		},
		StoreFeedback: func(frame uint32) {
			*memmap.PtrUint32(0x5D4594, ballCollideFeedbackFrameOffset4EBA00) = frame
		},
		ChangeTeam: changeTeamMembership_4196D0,
		CreateTeam: createTeamAt4191D0,
		BallStatus: UpdateGameBallStatus_4E8290,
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

func flagPickupTeamEligible418BC0(s *server.Server, team *server.Team) int32 {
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
