package opennox

import "github.com/opennox/opennox/v1/common/memmap"

const (
	gameBallStatusBlob4E8290    uintptr = 0x5D4594
	gameBallStatusOffset_75318C uintptr = 1567736

	teamFlagStatusBlob4E82C0 uintptr = 0x5D4594
)

func (s *Server) setGameBallStatus4E8290(state uint8, carrierNetCode uint16) int32 {
	record := gameBallStatusRecord4E8310()
	return gameBallStatusNative4E8290(record, state, carrierNetCode, func(recipient int32, state uint8, carrierNetCode uint16) int32 {
		return s.SendGameBallStatus_4D95F0(recipient, state, carrierNetCode)
	})
}

func updateGameBallStatus_4E8290(state uint8, carrierNetCode uint16) int32 {
	return noxServer.setGameBallStatus4E8290(state, carrierNetCode)
}

func gameBallStatusRecord4E8310() *gameBallStatusRecord4E8290 {
	return memmap.PtrT[gameBallStatusRecord4E8290](gameBallStatusBlob4E8290, gameBallStatusOffset_75318C)
}

func gameBallStatusPointer_4E8310() *gameBallStatusRecord4E8290 {
	return gameBallStatusGetter4E8310(gameBallStatusRecord4E8310())
}

func (s *Server) setTeamFlagStatus4E82C0(teamID, status, flagIndex uint8, carrierNetCode uint16) int32 {
	record := teamFlagStatusRecord4E8320(teamID)
	return teamFlagStatusNative4E82C0(record, teamID, status, flagIndex, carrierNetCode,
		func(recipient int32, teamID, status, flagIndex uint8, carrierNetCode uint16) int32 {
			return s.SendTeamFlagStatus_4D95A0(recipient, teamID, status, flagIndex, carrierNetCode)
		})
}

func updateTeamFlagStatus_4E82C0(teamID, status, flagIndex uint8, carrierNetCode uint16) int32 {
	return noxServer.setTeamFlagStatus4E82C0(teamID, status, flagIndex, carrierNetCode)
}

func teamFlagStatusRecord4E8320(teamID uint8) *teamFlagStatusRecord4E82C0 {
	base := memmap.PtrT[teamFlagStatusRecord4E82C0](teamFlagStatusBlob4E82C0, teamFlagStatusBaseOffset_753190)
	return teamFlagStatusGetter4E8320(base, uint32(teamID))
}

func teamFlagStatusPointer_4E8320(teamID uint8) *teamFlagStatusRecord4E82C0 {
	return teamFlagStatusRecord4E8320(teamID)
}
