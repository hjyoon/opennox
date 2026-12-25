package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

type game4WaypointRuntime struct {
	delete    func(*server.Object)
	move      func(*server.Object, types.Pointf)
	newObject func(string) *server.Object
	create    func(*server.Object, *server.Object, types.Pointf)
	buffed    func(*server.Object) bool
	confused  func(*server.Object) server.Dir16
}

var game4WaypointServices = func() game4WaypointRuntime {
	return game4WaypointRuntime{
		delete:    func(o *server.Object) { GetServer().DelayedDelete(o) },
		move:      Nox_xxx_unitMove_4E7010,
		newObject: func(name string) *server.Object { return GetServer().S().NewObjectByTypeID(name) },
		create:    func(o, owner *server.Object, pos types.Pointf) { GetServer().CreateObjectAt(o, owner, pos) },
		buffed:    func(o *server.Object) bool { return unitBuffTestLegacy4FF350(o, 3) != 0 },
		confused:  func(o *server.Object) server.Dir16 { return GetServer().S().PlayerConfusedDirection4F7A40(o) },
	}
}

func ClearPlayerWaypoints_4F7950(player *server.Object) {
	if player == nil || player.UpdateData == nil {
		return
	}
	clearPlayerWaypoints_4F7950((*server.PlayerUpdateData)(player.UpdateData), game4WaypointServices().delete)
}

func clearPlayerWaypoints_4F7950(update *server.PlayerUpdateData, deleteWaypoint func(*server.Object)) {
	for i := range update.CustomWaypoints {
		if wp := update.CustomWaypoints[i]; wp != nil {
			deleteWaypoint(wp)
		}
		update.CustomWaypoints[i] = nil
	}
	update.CustomWaypointRead, update.CustomWaypointWrite = 0, 0
}
