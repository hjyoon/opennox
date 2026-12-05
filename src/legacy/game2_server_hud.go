package legacy

/*
#include "game2_server_bridge.h"
*/
import "C"

var objectiveHUDDraw = objectiveHUDDrawIDs{ctf: C.sub_455CD0, flagball: C.sub_4560D0}

func ActivateCTFHUD_455A50(count int) int { return int(C.char(startCTFHUD455A50(byte(count)))) }

//export sub_455A00
func sub_455A00(show C.int) C.int {
	return C.int(updateCTFHUDVisibility_455A00(show != 0))
}

//export sub_455A50
func sub_455A50(count C.char) C.char {
	return C.char(startCTFHUD455A50(byte(count)))
}

//export sub_455C10
func sub_455C10() C.int {
	return C.int(hideCTFHUD455C10())
}

//export sub_455CD0
func sub_455CD0(w *C.nox_window, d *C.nox_window_data) C.int {
	return C.int(drawCTFHUD455CD0(asWindow(w), asWindowData(d)))
}

//export sub_455E70
func sub_455E70(index C.uchar) C.int {
	return C.int(setObjectiveHUDTeam455E70(byte(index)))
}

//export sub_455EE0
func sub_455EE0() C.int {
	return C.int(destroyCTFHUD455EE0())
}

//export sub_455F10
func sub_455F10(show C.int) C.int {
	return C.int(updateFlagBallHUDVisibility_455F10(show != 0))
}

//export sub_455F60
func sub_455F60() C.int {
	return C.int(startFlagBallHUD455F60())
}

//export sub_456050
func sub_456050() C.int {
	return C.int(hideFlagBallHUD456050())
}

//export sub_456070
func sub_456070() C.int {
	return C.int(LoadFlagBallHUD_456070())
}

//export sub_4560D0
func sub_4560D0(w *C.nox_window, d *C.nox_window_data) C.int {
	return C.int(drawFlagBallHUD4560D0(asWindow(w), asWindowData(d)))
}

//export sub_456240
func sub_456240() C.int {
	return C.int(destroyFlagBallHUD456240())
}

//export sub_455C30
func sub_455C30() C.int {
	return C.int(LoadCTFHUD_455C30())
}

//export sub_455D80
func sub_455D80(teamID C.uchar, flagState C.char) {
	setCTFHUDStatus_455D80(byte(teamID), byte(flagState))
}

//export sub_456140
func sub_456140(ballState C.uchar) {
	setFlagBallHUDStatus_456140(byte(ballState))
}
