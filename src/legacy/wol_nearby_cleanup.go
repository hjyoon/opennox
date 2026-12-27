package legacy

import "github.com/opennox/opennox/v1/client/gui"

// GAME.EXE 004A2692 stores the popup window.
var nearbyWOLPopup_7139D8 *gui.Window

// GAME.EXE 004A2650 addresses the nearby record table.
var nearbyWOLRecords_713848 [2500]*Nox_gui_server_ent_t

func closeNearbyWOLServers_4A2890() int32 {
	var result int32
	if win := nearbyWOLPopup_7139D8; win != nil {
		result = destroyClientWindow(win)
		nearbyWOLPopup_7139D8 = nil
	}
	worldWordStorage.nearbyServerCount_7139DC = 0
	clear(nearbyWOLRecords_713848[:])
	return result
}
