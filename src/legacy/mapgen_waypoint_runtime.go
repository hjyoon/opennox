package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"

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

func linkMapgenWaypointsWithCurrentKind_51D2C0(fromToken, toToken uint32) bool {
	kind := mapgenTileState_97CB60().waypointKind
	source := (*server.Waypoint)(resolveMapgenPointer(uintptr(fromToken)))
	target := (*server.Waypoint)(resolveMapgenPointer(uintptr(toToken)))
	return appendMapgenWaypointLink_51D300(source, target, kind)
}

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
func findMapgenWaypoint_51D1A0(position *mapgenWaypointPoint, world *server.Server) *server.Waypoint {
	worldPosition, ok := mapgenWaypointWorldPosition(position)
	if !ok {
		return nil
	}
	return mapgenServerInWorld(world).WPs.FindWaypointNear_579AD0(worldPosition)
}

func mapgenWaypointWords(world *server.Server) (kind *byte, autoLink *uint32) {
	if world != nil {
		placement := &world.MapgenWorkspace.Placement
		return &placement.WaypointKind, &placement.WaypointAutoLink
	}
	state := mapgenTileState_97CB60()
	return &state.waypointKind, &state.waypointAutoLink
}

func setMapgenWaypointKind_51D0F0(kind byte, world *server.Server) {
	selected, _ := mapgenWaypointWords(world)
	*selected = kind
}

func lastMapgenWaypoint(world *server.Server) *server.Waypoint {
	if world != nil {
		return world.MapgenWorkspace.Placement.LastWaypoint
	}
	return (*server.Waypoint)(*mapgenLastWaypoint_833960)
}

func setLastMapgenWaypoint(world *server.Server, waypoint *server.Waypoint) {
	if world != nil {
		world.MapgenWorkspace.Placement.LastWaypoint = waypoint
		return
	}
	storeForeignPointer(unsafe.Pointer(mapgenLastWaypoint_833960), unsafe.Pointer(waypoint))
}

// GAME.EXE 0051D120 publishes the new waypoint, adds optional links, then
// records it as the most recently created waypoint.
func createMapgenWaypoint_51D120(position *mapgenWaypointPoint, world *server.Server) *server.Waypoint {
	worldPosition, ok := mapgenWaypointWorldPosition(position)
	if !ok {
		return nil
	}
	created := mapgenServerInWorld(world).NewWaypoint(worldPosition)
	if created == nil {
		return nil
	}
	previous := lastMapgenWaypoint(world)
	kind, autoLink := mapgenWaypointWords(world)
	if previous != nil && *autoLink == 1 {
		forwardKind := *kind
		appendMapgenWaypointLink_51D300(previous, created, forwardKind)
		// 0051D17C reloads the kind before 0051D182 reloads the previous point.
		reverseKind := *kind
		previous = lastMapgenWaypoint(world)
		appendMapgenWaypointLink_51D300(created, previous, reverseKind)
	}
	setLastMapgenWaypoint(world, created)
	return created
}

func linkMapgenWaypointPositions_51D3F0(from, to *mapgenWaypointPoint, world *server.Server) bool {
	if from == nil || to == nil {
		return false
	}
	source := findMapgenWaypoint_51D1A0(from, world)
	if source == nil {
		return false
	}
	target := findMapgenWaypoint_51D1A0(to, world)
	if target == nil {
		return false
	}
	kind, _ := mapgenWaypointWords(world)
	return appendMapgenWaypointLink_51D300(source, target, *kind)
}

// GAME.EXE 00522C80 calls creation with the original position after a miss.
func ensureMapgenWaypoint_522C80(position *mapgenWaypointPoint, world *server.Server) *server.Waypoint {
	if existing := findMapgenWaypoint_51D1A0(position, world); existing != nil {
		return existing
	}
	return createMapgenWaypoint_51D120(position, world)
}
