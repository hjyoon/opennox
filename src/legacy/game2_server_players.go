package legacy

/*
#include "game2_server_bridge.h"
#include "map_find_player_start_4f7ab0.h"
*/
import "C"
import (
	"unsafe"
)

var serverPlayersState = (*C.nox_gui_server_players_state)(unsafe.Pointer(serverRoster))

var (
	_ [C.sizeof_nox_gui_server_team_entry]byte                        = [unsafe.Sizeof(serverRosterTeamEntry{})]byte{}
	_ [unsafe.Offsetof(C.nox_gui_server_team_entry{}.name)]byte       = [unsafe.Offsetof(serverRosterTeamEntry{}.teamName)]byte{}
	_ [unsafe.Offsetof(C.nox_gui_server_team_entry{}.team_id)]byte    = [unsafe.Offsetof(serverRosterTeamEntry{}.teamID)]byte{}
	_ [unsafe.Offsetof(C.nox_gui_server_team_entry{}.def_ind)]byte    = [unsafe.Offsetof(serverRosterTeamEntry{}.teamColorIndex)]byte{}
	_ [C.sizeof_nox_gui_server_player_entry]byte                      = [unsafe.Sizeof(serverRosterPlayerEntry{})]byte{}
	_ [unsafe.Offsetof(C.nox_gui_server_player_entry{}.name)]byte     = [unsafe.Offsetof(serverRosterPlayerEntry{}.playerName)]byte{}
	_ [unsafe.Offsetof(C.nox_gui_server_player_entry{}.net_code)]byte = [unsafe.Offsetof(serverRosterPlayerEntry{}.netCode)]byte{}
	_ [unsafe.Sizeof(serverRosterState{})]byte                        = [C.sizeof_nox_gui_server_players_state]byte{}
	_ [unsafe.Offsetof(serverRosterState{}.teams)]byte                = [unsafe.Offsetof(C.nox_gui_server_players_state{}.teams)]byte{}
)

//export nox_gui_server_players_storage
func nox_gui_server_players_storage() *C.nox_gui_server_players_state { return serverPlayersState }

//export sub_456500
func sub_456500() C.int { return C.int(refreshServerRoster_456500()) }

//export sub_456640
func sub_456640(w *C.nox_window, d *C.nox_window_data) C.int {
	return C.int(drawServerRoster_456640(asWindow(w), asWindowData(d)))
}

//export sub_456BB0
func sub_456BB0(team *C.nox_team_t) { joinServerRosterTeam_456BB0(asTeam(team)) }

//export sub_456D00
func sub_456D00(index C.int, out *C.wchar2_t) *C.wchar2_t {
	name := serverRosterSelectedName_456D00(int32(index), (*uint16)(unsafe.Pointer(out)))
	return (*C.wchar2_t)(unsafe.Pointer(name))
}

//export sub_456D60
func sub_456D60(destroy C.int) *C.int {
	closeServerRoster_456D60(destroy != 0)
	return nil
}

//export sub_456DF0
func sub_456DF0(id C.int) C.int { return C.int(removeServerRosterPlayer_456DF0(uint32(id))) }

//export sub_456E40
func sub_456E40(id, remove C.int) C.int {
	return C.int(findServerRosterPlayer_456E40(uint32(id), remove != 0))
}

//export sub_456EA0
func sub_456EA0(name *C.wchar2_t) C.int {
	return C.int(removeServerRosterTeam_456EA0((*uint16)(unsafe.Pointer(name))))
}

//export sub_456F10
func sub_456F10(name *C.wchar2_t, remove C.int) C.int {
	return C.int(findServerRosterTeam_456F10((*uint16)(unsafe.Pointer(name)), remove != 0))
}

//export sub_456FA0
func sub_456FA0() C.int { return C.int(resetServerRosterTeams_456FA0()) }

//export sub_457120
func sub_457120(team *C.nox_team_t) C.uchar {
	return C.uchar(serverRosterTeamColor_457120(asTeam(team)))
}

//export sub_457140
func sub_457140(id C.int, name *C.wchar2_t) C.int {
	return C.int(addServerRosterPlayer_457140(uint32(id), (*uint16)(unsafe.Pointer(name))))
}

//export sub_4571A0
func sub_4571A0(playerID, teamID C.int) C.int {
	return C.int(colorServerRosterPlayer_4571A0(uint32(playerID), uint32(teamID)))
}

//export sub_457350
func sub_457350(oldID, newID C.int) {
	remapServerRosterTeamID_457350(uint32(oldID), uint32(newID))
}

//export sub_4573A0
func sub_4573A0() C.int {
	return C.int(refreshOpenServerRoster_4573A0(serverSharedWindows.players != nil))
}

//export sub_4573B0
func sub_4573B0() { ResetRosterTeamJoinRequests_4573B0() }
