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

func addMapgenRoomPoint(raw *mapgenDecorByte, source *mapgenWaypointPoint) byte {
	if raw == nil {
		return 0
	}
	room := (*mapgenRankedRoom)(unsafe.Pointer(raw))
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

func mapgenConnectRoomHallWaypoints(theme, raw *mapgenDecorByte) {
	mapgenVisitRoomNeighbors(raw, func(neighbor *mapgenDecorByte, side legacyInt32) {
		kind := (*mapgenRankedRoom)(unsafe.Pointer(neighbor)).kind
		if !mapgenIsHall(uint32(kind)) || mapgenHallDirection(legacyInt32(kind)) != side {
			return
		}
		var from, to mapgenWaypointPoint
		mapgenHallPointOnEdge(neighbor, &from, true)
		addMapgenRoomPoint(raw, &from)
		mapgenHallPointCenter((*mapgenRoomGeometry)(unsafe.Pointer(neighbor)), &to)
		mapgenConnectRoomWaypointPair(theme, &from, &to)
	})
}

func mapgenConnectHallWaypoints(theme, raw *mapgenDecorByte) {
	var from mapgenWaypointPoint
	mapgenHallPointCenter((*mapgenRoomGeometry)(unsafe.Pointer(raw)), &from)
	mapgenVisitRoomNeighbors(raw, func(neighbor *mapgenDecorByte, side legacyInt32) {
		if mapgenRoomSideBlocked((*legacyUint32)(unsafe.Pointer(raw)), side) {
			return
		}
		var to mapgenWaypointPoint
		kind := (*mapgenRankedRoom)(unsafe.Pointer(neighbor)).kind
		if mapgenIsHall(uint32(kind)) {
			mapgenHallPointCenter((*mapgenRoomGeometry)(unsafe.Pointer(neighbor)), &to)
		} else {
			mapgenHallPointOnEdge(raw, &to, false)
			addMapgenRoomPoint(neighbor, &to)
		}
		mapgenConnectRoomWaypointPair(theme, &from, &to)
	})
}

func connectMapgenRoomLines(theme *mapgenDecorByte) {
	setMapgenWaypointKind(128)
	for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
		setMapgenProgress(0x9c)
		room := (*mapgenRankedRoom)(unsafe.Pointer(node))
		raw := (*mapgenDecorByte)(unsafe.Pointer(room))
		if room.kind == 1 {
			mapgenConnectRoomHallWaypoints(theme, raw)
		} else {
			mapgenConnectHallWaypoints(theme, raw)
		}
	}
}

func connectMapgenRoomPoints(theme *mapgenDecorByte) *mapgenDecorByte {
	if theme == nil || !mapgenBidirectionalRoomWaypoints(theme) {
		return theme
	}
	for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
		room := (*mapgenRankedRoom)(unsafe.Pointer(node))
		if room.kind != 1 {
			continue
		}
		setMapgenProgress(0x9c)
		points := room.points[:min(int(room.pointCount), len(room.points))]
		for first := range points {
			for second := range points {
				if first != second {
					linkMapgenWaypointPositions_51D3F0(&points[first], &points[second])
				}
			}
		}
	}
	return nil
}
