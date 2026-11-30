package legacy

import "github.com/opennox/opennox/v1/client/gui"

var game3NearbyWindow *gui.Window
var game3NearbyServers [2500]*Nox_gui_server_ent_t

func closeWOLNearby() int32 {
	var result int32
	if win := game3NearbyWindow; win != nil {
		result = destroyClientWindow(win)
		game3NearbyWindow = nil
	}
	worldWordStorage.nearby_server_count = 0
	clear(game3NearbyServers[:])
	return result
}
