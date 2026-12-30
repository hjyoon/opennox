package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func mapgenNearCoordinate_524660(a, b mapgenDecorFloat) bool {
	const toleranceOffset_583D10 = 0x583D10 - 0x581450
	difference := subX87Float32Memory(loadX87Float32(float32(a)), float32(b))
	tolerance := memmap.Float64(0x581450, toleranceOffset_583D10)
	// GAME.EXE 00524660 tests the x87 C0 flag, which is set for less
	// and unordered comparisons.
	return !(math.Abs(difference) >= tolerance)
}

func mapgenRoomSideBlocked_521AA0(room *legacyUint32, direction legacyInt32) bool {
	switch *room {
	case 1:
		return false
	case 2:
		return direction == 1
	case 3:
		return direction == 0
	case 4:
		return direction == 3
	case 5:
		return direction == 2
	default:
		// Compare the incoming 32-bit address at the room's native width.
		return uintptr(uint32(direction)) == uintptr(unsafe.Pointer(room))
	}
}

// 00522E10, 00524F64 and 00525543 reread the side's count after a visit.
// Only the hall waypoint pass checks for a blocked side at 00522E55.
func mapgenVisitRoomNeighbors(room *mapgenRoomRecord, checkBlockedSide bool, visit func(*mapgenRoomRecord, legacyInt32)) {
	for side := range room.links {
		direction := legacyInt32(side)
		if checkBlockedSide && mapgenRoomSideBlocked_521AA0(&room.kind, direction) {
			continue
		}
		links := &room.links[side]
		for slot := 0; slot < len(links) && slot < int(room.counts[side]); slot++ {
			if neighbor := mapgenRoomByToken(links[slot]); neighbor != nil {
				visit(neighbor, direction)
			}
		}
	}
}

func addMapgenRoomPoint_522CA0(room *mapgenRoomRecord, source *mapgenWaypointPoint) byte {
	if room == nil {
		return 0
	}
	count := int(room.pointCount)
	if count >= len(room.points) {
		return byte(count)
	}
	if source == nil {
		return 0
	}
	for _, old := range room.points[:count] {
		if mapgenNearCoordinate_524660(old.x, source.x) && mapgenNearCoordinate_524660(old.y, source.y) {
			return 1
		}
	}
	// GAME.EXE 00522D04 writes X before reading Y from the source.
	point := &room.points[count]
	point.x = source.x
	point.y = source.y
	room.pointCount++
	return byte(room.pointCount)
}

func mapgenConnectRoomWaypointPair(theme *mapgenThemeAlgorithm, from, to *mapgenWaypointPoint, world *server.Server) {
	ensureMapgenWaypoint_522C80(from, world)
	ensureMapgenWaypoint_522C80(to, world)
	linkMapgenWaypointPositions_51D3F0(from, to, world)
	// 00522DF4 and 00522EDC read DEBUG after linking the forward edge.
	if theme == nil || theme.debug == 0 {
		linkMapgenWaypointPositions_51D3F0(to, from, world)
	}
}

func mapgenConnectRoomHallWaypoints(theme *mapgenThemeAlgorithm, room *mapgenRoomRecord, world *server.Server) {
	mapgenVisitRoomNeighbors(room, false, func(neighbor *mapgenRoomRecord, side legacyInt32) {
		kind := neighbor.kind
		if !mapgenIsHall(uint32(kind)) || mapgenHallDirection_523920(legacyInt32(kind)) != side {
			return
		}
		var from, to mapgenWaypointPoint
		mapgenHallPointOnEdge(neighbor, &from, true)
		addMapgenRoomPoint_522CA0(room, &from)
		mapgenHallPointCenter(neighbor, &to)
		mapgenConnectRoomWaypointPair(theme, &from, &to, world)
	})
}

func mapgenConnectHallWaypoints(theme *mapgenThemeAlgorithm, hall *mapgenRoomRecord, world *server.Server) {
	var from mapgenWaypointPoint
	mapgenHallPointCenter(hall, &from)
	mapgenVisitRoomNeighbors(hall, true, func(neighbor *mapgenRoomRecord, _ legacyInt32) {
		var to mapgenWaypointPoint
		if mapgenIsHall(uint32(neighbor.kind)) {
			mapgenHallPointCenter(neighbor, &to)
		} else {
			mapgenHallPointOnEdge(hall, &to, false)
			addMapgenRoomPoint_522CA0(neighbor, &to)
		}
		mapgenConnectRoomWaypointPair(theme, &from, &to, world)
	})
}

func (layout *mapgenLayout) connectRoomLines_522D30(theme *mapgenThemeAlgorithm, world *server.Server) {
	setMapgenWaypointKind_51D0F0(128, world)
	for room := layout.rooms.head; room != nil; room = mapgenNextListedRoom(room) {
		setMapgenProgress(0x9c)
		if room.kind == 1 {
			mapgenConnectRoomHallWaypoints(theme, room, world)
		} else {
			mapgenConnectHallWaypoints(theme, room, world)
		}
	}
}

func (layout *mapgenLayout) connectRoomPoints_522F40(theme *mapgenThemeAlgorithm, world *server.Server) *mapgenThemeAlgorithm {
	if theme == nil || theme.debug != 0 {
		return theme
	}
	for room := layout.rooms.head; room != nil; room = mapgenNextListedRoom(room) {
		if room.kind != 1 {
			continue
		}
		setMapgenProgress(0x9c)
		// 00522FAD and 00522FC0 reload the count at the end of each
		// inner and outer iteration.
		for first := 0; first < len(room.points) && first < int(room.pointCount); first++ {
			for second := 0; second < len(room.points) && second < int(room.pointCount); second++ {
				if first != second {
					linkMapgenWaypointPositions_51D3F0(&room.points[first], &room.points[second], world)
				}
			}
		}
	}
	return nil
}
