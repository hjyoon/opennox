package legacy

/*
#include "defs.h"
*/
import "C"

//export sub_4E8290
func sub_4E8290(ballState uint8, carrierNetCode uint16) int32 {
	return UpdateGameBallStatus_4E8290(ballState, carrierNetCode)
}

//export sub_4E82C0
func sub_4E82C0(teamID, flagState, flagMaterialIndex uint8, carrierNetCode uint16) int32 {
	return UpdateTeamFlagStatus_4E82C0(teamID, flagState, flagMaterialIndex, carrierNetCode)
}

//export sub_4E8310
func sub_4E8310() *C.nox_game_ball_status_t {
	return (*C.nox_game_ball_status_t)(GameBallStatusPointer_4E8310())
}

//export sub_4E8320
func sub_4E8320(teamID uint8) *C.nox_team_flag_status_t {
	return (*C.nox_team_flag_status_t)(TeamFlagStatusPointer_4E8320(teamID))
}
