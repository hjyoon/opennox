package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	objectiveStatusBlob_5D4594  uintptr = 0x5D4594
	gameBallStatusOffset_75318C         = 0x75318C - objectiveStatusBlob_5D4594
)

var (
	UpdateGameBallStatus_4E8290 = func(ballState uint8, carrierNetCode uint16) int32 {
		return publishGameBallStatus_4E8290(GetServer().S(), ballState, carrierNetCode)
	}
	UpdateTeamFlagStatus_4E82C0 = func(teamID, flagState, material uint8, carrierNetCode uint16) int32 {
		return publishTeamFlagStatus_4E82C0(GetServer().S(), teamID, flagState, material, carrierNetCode)
	}
	GameBallStatusPointer_4E8310 = func() unsafe.Pointer {
		return unsafe.Pointer(gameBallStatusRecordInWorld_4E8310(nil))
	}
	TeamFlagStatusPointer_4E8320 = func(teamID uint8) unsafe.Pointer {
		return unsafe.Pointer(teamFlagStatusRecordInWorld_4E8320(nil, teamID))
	}
)

func gameBallStatusRecordInWorld_4E8310(world *server.Server) *server.GameBallStatusRecord {
	if !usesSharedMapState(world) {
		return world.GameBallStatusRecord_4E8310()
	}
	return gameBallStatusGetter4E8310(memmap.PtrT[server.GameBallStatusRecord](objectiveStatusBlob_5D4594, gameBallStatusOffset_75318C))
}

func teamFlagStatusRecordInWorld_4E8320(world *server.Server, teamID uint8) *server.TeamFlagStatusRecord {
	if !usesSharedMapState(world) {
		return world.TeamFlagStatusRecord_4E8320(teamID)
	}
	base := memmap.PtrT[server.TeamFlagStatusRecord](objectiveStatusBlob_5D4594, teamFlagStatusBaseOffset_753190)
	return teamFlagStatusGetter4E8320(base, uint32(teamID))
}

func publishGameBallStatus_4E8290(world *server.Server, ballState uint8, carrierNetCode uint16) int32 {
	return gameBallStatusNative4E8290(gameBallStatusRecordInWorld_4E8310(world),
		ballState, carrierNetCode, world.SendGameBallStatus_4D95F0)
}

func publishTeamFlagStatus_4E82C0(world *server.Server, teamID, flagState, material uint8, carrierNetCode uint16) int32 {
	return teamFlagStatusNative4E82C0(teamFlagStatusRecordInWorld_4E8320(world, teamID),
		teamID, flagState, material, carrierNetCode, world.SendTeamFlagStatus_4D95A0)
}

// UpdateGameBallStatusInWorld_4E8290 stores and broadcasts the ball status in the specified game.
func UpdateGameBallStatusInWorld_4E8290(world *server.Server, ballState uint8, carrierNetCode uint16) int32 {
	if usesSharedMapState(world) {
		return UpdateGameBallStatus_4E8290(ballState, carrierNetCode)
	}
	return publishGameBallStatus_4E8290(world, ballState, carrierNetCode)
}

func gameBallStatusPublisher_4E8290(world *server.Server) func(uint8, uint16) int32 {
	return func(ballState uint8, carrierNetCode uint16) int32 {
		return UpdateGameBallStatusInWorld_4E8290(world, ballState, carrierNetCode)
	}
}

func teamFlagStatusPublisher_4E82C0(world *server.Server) func(uint8, uint8, uint8, uint16) int32 {
	return func(teamID, flagState, material uint8, carrierNetCode uint16) int32 {
		if usesSharedMapState(world) {
			return UpdateTeamFlagStatus_4E82C0(teamID, flagState, material, carrierNetCode)
		}
		return publishTeamFlagStatus_4E82C0(world, teamID, flagState, material, carrierNetCode)
	}
}
