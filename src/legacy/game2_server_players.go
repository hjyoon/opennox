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
	_ [unsafe.Offsetof(C.nox_gui_server_team_entry{}.name)]byte       = [unsafe.Offsetof(serverRosterTeamEntry{}.name)]byte{}
	_ [unsafe.Offsetof(C.nox_gui_server_team_entry{}.team_id)]byte    = [unsafe.Offsetof(serverRosterTeamEntry{}.id)]byte{}
	_ [unsafe.Offsetof(C.nox_gui_server_team_entry{}.def_ind)]byte    = [unsafe.Offsetof(serverRosterTeamEntry{}.defaultIndex)]byte{}
	_ [C.sizeof_nox_gui_server_player_entry]byte                      = [unsafe.Sizeof(serverRosterPlayerEntry{})]byte{}
	_ [unsafe.Offsetof(C.nox_gui_server_player_entry{}.name)]byte     = [unsafe.Offsetof(serverRosterPlayerEntry{}.name)]byte{}
	_ [unsafe.Offsetof(C.nox_gui_server_player_entry{}.net_code)]byte = [unsafe.Offsetof(serverRosterPlayerEntry{}.netCode)]byte{}
	_ [unsafe.Sizeof(serverRosterState{})]byte                        = [C.sizeof_nox_gui_server_players_state]byte{}
	_ [unsafe.Offsetof(serverRosterState{}.teams)]byte                = [unsafe.Offsetof(C.nox_gui_server_players_state{}.teams)]byte{}
)

//export nox_gui_server_players_storage
func nox_gui_server_players_storage() *C.nox_gui_server_players_state { return serverPlayersState }

func g2ServerFirst(head *C.nox_list_item_t) unsafe.Pointer {
	return unsafe.Pointer(accessListNativeNext416720((*accessListNode416720)(unsafe.Pointer(head))))
}
func g2ServerNext(p unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(accessListNativeNext416720((*accessListNode416720)(p)))
}
func g2ServerClearList(head *C.nox_list_item_t) {
	clearServerRosterList((*accessListNode416720)(unsafe.Pointer(head)))
}

//export sub_456500
func sub_456500() C.int { return C.int(refreshServerRoster()) }

//export sub_456640
func sub_456640(w *C.nox_window, d *C.nox_window_data) C.int {
	root := serverSharedWindows.players
	if w == nil || d == nil || root == nil {
		return 0
	}
	g2ServerDrawBackground(w, d, true)
	if g2ServerGame(1) && !g2ServerGame(0x8000) && C.sub_40A740() == 0 {
		teams, assign := g2ServerChild(root, 10502), g2ServerChild(root, 10503)
		if teams == nil || assign == nil {
			return 1
		}
		if int32(g2ServerEvent(teams, 16404, 0, 0)) < 0 {
			g2ServerEnabled(assign, false)
		} else {
			players := g2ServerChild(root, 10501)
			var selections *int32
			if players != nil {
				selections = (*int32)(unsafe.Pointer(g2ServerEvent(players, 16404, 0, 0)))
			}
			g2ServerEnabled(assign, selections != nil && *selections >= 0)
		}
	}
	teams := g2ServerChild(root, 10502)
	if teams != nil && int32(g2ServerEvent(teams, 16404, 0, 0)) < 0 {
		g2ServerEnabled(serverSharedWindows.remove_team, false)
		g2ServerEnabled(serverSharedWindows.rename_team, false)
	}
	return 1
}

//export sub_456BB0
func sub_456BB0(team *C.nox_team_t) {
	local := (*C.nox_playerInfo)(unsafe.Pointer(uintptr(worldOwnerStorage.local_player_word)))
	if team == nil || (local != nil && (local.field_4&1 != 0 || local.field_3680&1 != 0)) {
		return
	}
	server := g2ServerGame(1)
	value := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(clientPlayerNetCode))
	if value == nil {
		return
	}
	if C.nox_xxx_servObjectHasTeam_419130(value) != 0 {
		if !server {
			C.sub_419960(team, value, C.short(clientPlayerNetCode))
			*g2ServerWord(1045696)++
			return
		}
		C.sub_4196D0(unsafe.Pointer(value), unsafe.Pointer(team), C.int(clientPlayerNetCode), 1)
		if !g2ServerGame(128) {
			p := C.nox_common_playerInfoGetByID_417040(C.int(clientPlayerNetCode))
			if p != nil && p.playerUnit != nil {
				var pos C.float2
				C.nox_xxx_mapFindPlayerStart_4F7AB0(&pos, p.playerUnit)
				nox_xxx_unitMove_4E7010(p.playerUnit, &pos)
			}
		}
	} else if server {
		nox_xxx_createAtImpl_4191D0(team.field_57, value, 1, C.int(clientPlayerNetCode), 1)
	} else {
		C.sub_419900(team, value, C.short(clientPlayerNetCode))
	}
	*g2ServerWord(1045696)++
}

//export sub_456D00
func sub_456D00(index C.int, out *C.wchar2_t) *C.wchar2_t {
	root := serverSharedWindows.players
	if out == nil || root == nil || index < 0 {
		return nil
	}
	w := g2ServerChild(root, 10502)
	if w == nil {
		return nil
	}
	line := (*C.wchar2_t)(unsafe.Pointer(g2ServerEvent(w, 16406, uintptr(index), 0)))
	if line == nil {
		return nil
	}
	buf, free := g2ServerTemp(56)
	defer free()
	p := (*C.wchar2_t)(unsafe.Pointer(&buf[0]))
	copyWideString(p, line)
	name := C.nox_wcstok(p, (*C.wchar2_t)(internWStr("\t\n\r")))
	if name == nil {
		return nil
	}
	return copyWideString(out, name)
}

//export sub_456D60
func sub_456D60(destroy C.int) *C.int {
	clearServerRosterWindows(destroy != 0)
	return nil
}

//export sub_456DF0
func sub_456DF0(id C.int) C.int { return C.int(removeServerRosterPlayer(uint32(id))) }

//export sub_456E40
func sub_456E40(id, remove C.int) C.int {
	return C.int(findServerRosterPlayer(uint32(id), remove != 0))
}

//export sub_456EA0
func sub_456EA0(name *C.wchar2_t) C.int {
	return C.int(removeServerRosterTeam((*uint16)(unsafe.Pointer(name))))
}

//export sub_456F10
func sub_456F10(name *C.wchar2_t, remove C.int) C.int {
	return C.int(findServerRosterTeam((*uint16)(unsafe.Pointer(name)), remove != 0))
}

//export sub_456FA0
func sub_456FA0() C.int { return C.int(resetServerRosterTeams()) }

//export sub_457120
func sub_457120(team *C.nox_team_t) C.uchar { return C.uchar(serverRosterTeamColor(asTeam(team))) }

//export sub_457140
func sub_457140(id C.int, name *C.wchar2_t) C.int {
	return C.int(addServerRosterPlayer(uint32(id), (*uint16)(unsafe.Pointer(name))))
}

//export sub_4571A0
func sub_4571A0(playerID, teamID C.int) C.int {
	return C.int(colorServerRosterPlayer(uint32(playerID), uint32(teamID)))
}

//export sub_457350
func sub_457350(oldID, newID C.int) {
	old := uint32(uint8(oldID))
	for p := g2ServerFirst(&serverPlayersState.teams); p != nil; p = g2ServerNext(p) {
		team := (*C.nox_gui_server_team_entry)(p)
		if uint32(team.team_id) == old {
			team.team_id = C.uint32_t(uint8(newID))
		}
	}
}

//export sub_4573A0
func sub_4573A0() C.int {
	if serverSharedWindows.players != nil {
		return sub_456500()
	}
	return 0
}

//export sub_4573B0
func sub_4573B0() { Sub_4573B0() }
