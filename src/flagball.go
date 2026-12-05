package opennox

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	objectiveStatusBlob_5D4594  uintptr = 0x5D4594
	gameBallStatusOffset_75318C         = 0x75318C - objectiveStatusBlob_5D4594
)

func (s *Server) setGameBallStatus4E8290(ballState uint8, carrierNetCode uint16) int32 {
	record := liveGameBallStatusRecord_4E8310()
	return gameBallStatusNative4E8290(record, ballState, carrierNetCode, func(recipient int32, ballState uint8, carrierNetCode uint16) int32 {
		return s.SendGameBallStatus_4D95F0(recipient, ballState, carrierNetCode)
	})
}

func updateGameBallStatus_4E8290(ballState uint8, carrierNetCode uint16) int32 {
	return noxServer.setGameBallStatus4E8290(ballState, carrierNetCode)
}

func liveGameBallStatusRecord_4E8310() *server.GameBallStatusRecord {
	return memmap.PtrT[server.GameBallStatusRecord](objectiveStatusBlob_5D4594, gameBallStatusOffset_75318C)
}

func gameBallStatusPointer_4E8310() *server.GameBallStatusRecord {
	return gameBallStatusGetter4E8310(liveGameBallStatusRecord_4E8310())
}

func (s *Server) setTeamFlagStatus4E82C0(teamID, flagState, flagMaterialIndex uint8, carrierNetCode uint16) int32 {
	record := liveTeamFlagStatusRecord_4E8320(teamID)
	return teamFlagStatusNative4E82C0(record, teamID, flagState, flagMaterialIndex, carrierNetCode,
		func(recipient int32, teamID, flagState, flagMaterialIndex uint8, carrierNetCode uint16) int32 {
			return s.SendTeamFlagStatus_4D95A0(recipient, teamID, flagState, flagMaterialIndex, carrierNetCode)
		})
}

func updateTeamFlagStatus_4E82C0(teamID, flagState, flagMaterialIndex uint8, carrierNetCode uint16) int32 {
	return noxServer.setTeamFlagStatus4E82C0(teamID, flagState, flagMaterialIndex, carrierNetCode)
}

func liveTeamFlagStatusRecord_4E8320(teamID uint8) *server.TeamFlagStatusRecord {
	base := memmap.PtrT[server.TeamFlagStatusRecord](objectiveStatusBlob_5D4594, teamFlagStatusBaseOffset_753190)
	return teamFlagStatusGetter4E8320(base, uint32(teamID))
}

func teamFlagStatusPointer_4E8320(teamID uint8) *server.TeamFlagStatusRecord {
	return liveTeamFlagStatusRecord_4E8320(teamID)
}
