package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// mapgenWaypointPoint is the two-float position shared by room origins, hall
// connection points, and waypoints during map generation.
type mapgenWaypointPoint struct {
	x mapgenDecorFloat // PE32 +0x00. 00521889 reads the room origin's X coordinate.
	y mapgenDecorFloat // PE32 +0x04. 0052188E reads the room origin's Y coordinate.
}

var (
	_ = [1]struct{}{}[8-unsafe.Sizeof(mapgenWaypointPoint{})]
	_ = [1]struct{}{}[4-unsafe.Offsetof(mapgenWaypointPoint{}.y)]
)

func mapgenLinkWaypoints(from, to *server.Waypoint, kind byte) bool {
	if from == nil || to == nil || from == to || from.LinkCount >= 31 {
		return false
	}
	for _, link := range from.Links[:from.LinkCount] {
		if link.Waypoint == to && link.LinkFlags == kind {
			return false
		}
	}
	point := &from.Links[from.LinkCount]
	// The next slot belongs to C and can still contain an unused pointer.
	storeForeignPointer(unsafe.Pointer(&point.Waypoint), unsafe.Pointer(to))
	point.LinkFlags = kind
	from.LinkCount++
	return true
}

func mapgenFindWaypoint(position *mapgenWaypointPoint) *server.Waypoint {
	var fixed mapgenWorldPoint
	if !mapgenFixWorldCoords((*mapgenWorldPoint)(unsafe.Pointer(position)), &fixed) {
		return nil
	}
	return GetServer().S().WPs.FindWaypointNear_579AD0(types.Ptf(fixed.x, fixed.y))
}

func setMapgenWaypointKind(kind byte) {
	*memmap.PtrUint8(mapgenWaypointStateBase, mapgenWaypointKindOffset_97CB9C) = kind
}

func addMapgenWaypoint(position *mapgenWaypointPoint) *server.Waypoint {
	var fixed mapgenWorldPoint
	if !mapgenFixWorldCoords((*mapgenWorldPoint)(unsafe.Pointer(position)), &fixed) {
		return nil
	}
	created := GetServer().S().NewWaypoint(types.Ptf(fixed.x, fixed.y))
	if created == nil {
		return nil
	}
	last := (*server.Waypoint)(*mapgenLastWaypoint_833960)
	if last != nil && memmap.Uint32(mapgenWaypointStateBase, mapgenWaypointAutoLinkOffset_97CBA0) == 1 {
		mapgenLinkWaypoints(last, created, memmap.Uint8(mapgenWaypointStateBase, mapgenWaypointKindOffset_97CB9C))
		mapgenLinkWaypoints(created, (*server.Waypoint)(*mapgenLastWaypoint_833960), memmap.Uint8(mapgenWaypointStateBase, mapgenWaypointKindOffset_97CB9C))
	}
	storeForeignPointer(unsafe.Pointer(mapgenLastWaypoint_833960), unsafe.Pointer(created))
	return created
}

func linkMapgenWaypointPositions(from, to *mapgenWaypointPoint) bool {
	if from == nil || to == nil {
		return false
	}
	source := mapgenFindWaypoint(from)
	if source == nil {
		return false
	}
	target := mapgenFindWaypoint(to)
	if target == nil {
		return false
	}
	kind := memmap.Uint8(mapgenWaypointStateBase, mapgenWaypointKindOffset_97CB9C)
	return mapgenLinkWaypoints(source, target, kind)
}

func ensureMapgenWaypoint(position *mapgenWaypointPoint) *server.Waypoint {
	if existing := mapgenFindWaypoint(position); existing != nil {
		return existing
	}
	return addMapgenWaypoint(position)
}
