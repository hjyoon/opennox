package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func mapgenNearCoordinate(a, b mapgenDecorFloat) bool {
	difference := float64(float32(a - b))
	if mapgenFloatEvalMethod > 0 {
		difference = float64(a) - float64(b)
	}
	return math.Abs(difference) < memmap.Float64(0x581450, 10432)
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
	if raw == nil || source == nil {
		return 0
	}
	room := (*mapgenRankedRoom)(unsafe.Pointer(raw))
	point := source
	count := int(room.pointCount)
	if count >= len(room.points) {
		return byte(count)
	}
	for _, old := range room.points[:count] {
		if mapgenNearCoordinate(old.field_0, point.field_0) && mapgenNearCoordinate(old.field_4, point.field_4) {
			return 1
		}
	}
	room.points[count] = *point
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
	ensureMapgenWaypoint(from)
	ensureMapgenWaypoint(to)
	linkMapgenWaypointPositions(from, to)
	if mapgenBidirectionalRoomWaypoints(theme) {
		linkMapgenWaypointPositions(to, from)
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
					linkMapgenWaypointPositions(&points[first], &points[second])
				}
			}
		}
	}
	return nil
}
