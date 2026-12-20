package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func mapgenNearCoordinate(a, b mapgenDecorFloat) bool {
	const toleranceOffset_583D10 = 0x583D10 - 0x581450
	difference := subX87Float32Memory(loadX87Float32(float32(a)), float32(b))
	tolerance := memmap.Float64(0x581450, toleranceOffset_583D10)
	// GAME.EXE 00524660 tests the x87 C0 flag, which is set for less
	// and unordered comparisons.
	return !(math.Abs(difference) >= tolerance)
}

func mapgenRoomSideBlocked(room *legacyUint32, direction legacyInt32) bool {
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

func mapgenVisitRoomNeighbors(raw *mapgenDecorByte, visit func(*mapgenDecorByte, legacyInt32)) {
	links := (*mapgenRoomLinkRecord)(unsafe.Pointer(raw))
	for direction := range links.links {
		count := min(int(links.counts[direction]), len(links.links[direction]))
		for _, token := range links.links[direction][:count] {
			neighbor := mapgenResolveRoomLinkRecord(token)
			if neighbor != nil {
				visit((*mapgenDecorByte)(unsafe.Pointer(neighbor)), legacyInt32(direction))
			}
		}
	}
}

func addMapgenRoomPoint_522CA0(room *mapgenRankedRoom, source *mapgenWaypointPoint) byte {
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
		if mapgenNearCoordinate(old.x, source.x) && mapgenNearCoordinate(old.y, source.y) {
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

func mapgenBidirectionalRoomWaypoints(theme *mapgenDecorByte) bool {
	if theme == nil {
		return true
	}
	words := (*[mapgenThemeWordCount]legacyUint32)(unsafe.Pointer(theme))
	return words[15] == 0
}

func mapgenConnectRoomWaypointPair(theme *mapgenDecorByte, from, to *mapgenWaypointPoint) {
	ensureMapgenWaypoint_522C80(from)
	ensureMapgenWaypoint_522C80(to)
	linkMapgenWaypointPositions_51D3F0(from, to)
	if mapgenBidirectionalRoomWaypoints(theme) {
		linkMapgenWaypointPositions_51D3F0(to, from)
	}
}

// The waypoint pass checks a hall's entrance once per side at 00522E55,
// and rereads the side's count after visiting each neighbor.
func mapgenVisitWaypointNeighbors(room *mapgenRankedRoom, visit func(*mapgenRankedRoom, legacyInt32)) {
	checkBlockedSide := room.kind != 1
	for side := range room.links {
		direction := legacyInt32(side)
		if checkBlockedSide && mapgenRoomSideBlocked(&room.kind, direction) {
			continue
		}
		links := &room.links[side]
		for slot := 0; slot < len(links) && slot < int(room.counts[side]); slot++ {
			if neighbor := mapgenRankedRoomByToken(links[slot]); neighbor != nil {
				visit(neighbor, direction)
			}
		}
	}
}

func mapgenConnectRoomHallWaypoints(theme *mapgenDecorByte, room *mapgenRankedRoom) {
	mapgenVisitWaypointNeighbors(room, func(neighbor *mapgenRankedRoom, side legacyInt32) {
		kind := neighbor.kind
		if !mapgenIsHall(uint32(kind)) || mapgenHallDirection(legacyInt32(kind)) != side {
			return
		}
		var from, to mapgenWaypointPoint
		mapgenHallPointOnEdge((*mapgenDecorByte)(unsafe.Pointer(neighbor)), &from, true)
		addMapgenRoomPoint_522CA0(room, &from)
		mapgenHallPointCenter(&neighbor.mapgenRoomGeometry, &to)
		mapgenConnectRoomWaypointPair(theme, &from, &to)
	})
}

func mapgenConnectHallWaypoints(theme *mapgenDecorByte, hall *mapgenRankedRoom) {
	var from mapgenWaypointPoint
	mapgenHallPointCenter(&hall.mapgenRoomGeometry, &from)
	mapgenVisitWaypointNeighbors(hall, func(neighbor *mapgenRankedRoom, _ legacyInt32) {
		var to mapgenWaypointPoint
		if mapgenIsHall(uint32(neighbor.kind)) {
			mapgenHallPointCenter(&neighbor.mapgenRoomGeometry, &to)
		} else {
			mapgenHallPointOnEdge((*mapgenDecorByte)(unsafe.Pointer(hall)), &to, false)
			addMapgenRoomPoint_522CA0(neighbor, &to)
		}
		mapgenConnectRoomWaypointPair(theme, &from, &to)
	})
}

func connectMapgenRoomLines_522D30(theme *mapgenDecorByte) {
	setMapgenWaypointKind(128)
	for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
		setMapgenProgress(0x9c)
		room := (*mapgenRankedRoom)(unsafe.Pointer(node))
		if room.kind == 1 {
			mapgenConnectRoomHallWaypoints(theme, room)
		} else {
			mapgenConnectHallWaypoints(theme, room)
		}
	}
}

func connectMapgenRoomPoints_522F40(theme *mapgenDecorByte) *mapgenDecorByte {
	if theme == nil || !mapgenBidirectionalRoomWaypoints(theme) {
		return theme
	}
	for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
		room := (*mapgenRankedRoom)(unsafe.Pointer(node))
		if room.kind != 1 {
			continue
		}
		setMapgenProgress(0x9c)
		// 00522FAD and 00522FC0 reload the count at the end of each
		// inner and outer iteration.
		for first := 0; first < len(room.points) && first < int(room.pointCount); first++ {
			for second := 0; second < len(room.points) && second < int(room.pointCount); second++ {
				if first != second {
					linkMapgenWaypointPositions_51D3F0(&room.points[first], &room.points[second])
				}
			}
		}
	}
	return nil
}
