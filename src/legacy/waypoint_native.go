package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func allocateMapgenWaypoint_579E70() *server.Waypoint {
	ptr, _ := alloc.Calloc(1, unsafe.Sizeof(server.Waypoint{}))
	wp := (*server.Waypoint)(ptr)
	if wp != nil {
		wp.Flags = server.WaypointFlagGenerated
	}
	return wp
}

func waypointNext579870(wp *server.Waypoint) *server.Waypoint {
	return wp.Next()
}
