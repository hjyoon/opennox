package opennox

import "github.com/opennox/opennox/v1/server"

const teamFlagStatusBaseOffset_753190 = 0x753190 - objectiveStatusBlob_5D4594

type teamFlagStatusHooks4E82C0 struct {
	storeTeamID            func(uint8)
	storeFlagMaterialIndex func(uint8)
	storeFlagState         func(uint8)
	storeCarrierNetCode    func(uint16)
	send                   func(int32, uint8, uint8, uint8, uint16) int32
}

func teamFlagStatusRecordOffset4E82C0(teamID uint8) uintptr {
	return teamFlagStatusBaseOffset_753190 + uintptr(teamID)*server.TeamFlagStatusRecordSizePE32
}

// GAME.EXE 004E82C0 (PE32 file offset 0xE82C0) fills the team flag record before broadcasting it.
func teamFlagStatus4E82C0(
	teamID, flagState, flagMaterialIndex uint8,
	carrierNetCode uint16,
	hooks teamFlagStatusHooks4E82C0,
) int32 {
	hooks.storeTeamID(teamID)
	hooks.storeFlagMaterialIndex(flagMaterialIndex)
	hooks.storeFlagState(flagState)
	hooks.storeCarrierNetCode(carrierNetCode)
	return hooks.send(server.ImportantBroadcastRecipient, teamID, flagState, flagMaterialIndex, carrierNetCode)
}

func teamFlagStatusNative4E82C0(
	record *server.TeamFlagStatusRecord,
	teamID, flagState, flagMaterialIndex uint8,
	carrierNetCode uint16,
	send func(int32, uint8, uint8, uint8, uint16) int32,
) int32 {
	return teamFlagStatus4E82C0(teamID, flagState, flagMaterialIndex, carrierNetCode, teamFlagStatusHooks4E82C0{
		storeTeamID: func(value uint8) {
			record.TeamID = value
		},
		storeFlagMaterialIndex: func(value uint8) {
			record.FlagMaterialIndex = value
		},
		storeFlagState: func(value uint8) {
			record.State = value
		},
		storeCarrierNetCode: func(value uint16) {
			record.CarrierNetCode = value
		},
		send: send,
	})
}
