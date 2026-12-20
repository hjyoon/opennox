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

// appendMapgenWaypointLink_51D300 adds a directed edge. GAME.EXE 0051D30D
// limits the 32-slot array to 31 active links.
func appendMapgenWaypointLink_51D300(source, target *server.Waypoint, kind byte) bool {
	if source == nil || target == nil || source.LinkCount >= 31 || source == target {
		return false
	}
	for _, link := range source.Links[:source.LinkCount] {
		if link.Waypoint == target && link.LinkFlags == kind {
			return false
		}
	}
	nextLink := &source.Links[source.LinkCount]
	// The next slot belongs to C and can still contain an unused pointer.
	storeForeignPointer(unsafe.Pointer(&nextLink.Waypoint), unsafe.Pointer(target))
	nextLink.LinkFlags = kind
	source.LinkCount++
	return true
}

func mapgenWaypointWorldPosition(position *mapgenWaypointPoint) (types.Pointf, bool) {
	if position == nil {
		return types.Pointf{}, false
	}
	local := mapgenWorldPoint{x: float32(position.x), y: float32(position.y)}
	var fixed mapgenWorldPoint
	mapgenFixWorldCoords_4D3D90(&local, &fixed)
	return types.Ptf(fixed.x, fixed.y), true
}

// GAME.EXE 0051D1A0 transforms the position before the published-list lookup.
func findMapgenWaypoint_51D1A0(position *mapgenWaypointPoint) *server.Waypoint {
	worldPosition, ok := mapgenWaypointWorldPosition(position)
	if !ok {
		return nil
	}
	return GetServer().S().WPs.FindWaypointNear_579AD0(worldPosition)
}

func setMapgenWaypointKind(kind byte) {
	*memmap.PtrUint8(mapgenWaypointStateBase, mapgenWaypointKindOffset_97CB9C) = kind
}

// GAME.EXE 0051D120 publishes the new waypoint, adds optional links, then
// records it as the most recently created waypoint.
func createMapgenWaypoint_51D120(position *mapgenWaypointPoint) *server.Waypoint {
	worldPosition, ok := mapgenWaypointWorldPosition(position)
	if !ok {
		return nil
	}
	created := GetServer().S().NewWaypoint(worldPosition)
	if created == nil {
		return nil
	}
	previous := (*server.Waypoint)(*mapgenLastWaypoint_833960)
	if previous != nil && memmap.Uint32(mapgenWaypointStateBase, mapgenWaypointAutoLinkOffset_97CBA0) == 1 {
		forwardKind := memmap.Uint8(mapgenWaypointStateBase, mapgenWaypointKindOffset_97CB9C)
		appendMapgenWaypointLink_51D300(previous, created, forwardKind)
		// 0051D17C reloads the kind before 0051D182 reloads the previous point.
		reverseKind := memmap.Uint8(mapgenWaypointStateBase, mapgenWaypointKindOffset_97CB9C)
		previous = (*server.Waypoint)(*mapgenLastWaypoint_833960)
		appendMapgenWaypointLink_51D300(created, previous, reverseKind)
	}
	storeForeignPointer(unsafe.Pointer(mapgenLastWaypoint_833960), unsafe.Pointer(created))
	return created
}

func linkMapgenWaypointPositions_51D3F0(from, to *mapgenWaypointPoint) bool {
	if from == nil || to == nil {
		return false
	}
	source := findMapgenWaypoint_51D1A0(from)
	if source == nil {
		return false
	}
	target := findMapgenWaypoint_51D1A0(to)
	if target == nil {
		return false
	}
	kind := memmap.Uint8(mapgenWaypointStateBase, mapgenWaypointKindOffset_97CB9C)
	return appendMapgenWaypointLink_51D300(source, target, kind)
}

// GAME.EXE 00522C80 calls creation with the original position after a miss.
func ensureMapgenWaypoint_522C80(position *mapgenWaypointPoint) *server.Waypoint {
	if existing := findMapgenWaypoint_51D1A0(position); existing != nil {
		return existing
	}
	return createMapgenWaypoint_51D120(position)
}
