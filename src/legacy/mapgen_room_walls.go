package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
)

func mapgenRoomFloat(bits legacyUint32) mapgenDecorFloat {
	return mapgenDecorFloat(math.Float32frombits(uint32(bits)))
}

func mapgenPlaceRoomBoundary(room *mapgenRoomGeometry) {
	mapgenWalkRoomBoundary(room, func(point *mapgenWaypointPoint, direction legacyInt32) {
		selectMapgenWallDirection_526D50(direction)
		placeMapgenWall_526E60(&point.x)
	}, func(point *mapgenWaypointPoint, count legacyInt32, axis int) {
		mapgenPlaceWallStrip(point, count, axis)
	})
}

func mapgenWalkRoomBoundary(room *mapgenRoomGeometry, corner func(*mapgenWaypointPoint, legacyInt32),
	strip func(*mapgenWaypointPoint, legacyInt32, int)) {
	// GAME.EXE 00524E00 starts each strip one cell after the corner.
	const cellSize = float32(mapgenCellSize)
	for _, edge := range [...]struct {
		yBound         int
		leftDirection  legacyInt32
		rightDirection legacyInt32
	}{
		{mapgenBoundMinY, 8, 9},
		{mapgenBoundMaxY, 7, 10},
	} {
		point := mapgenWaypointPoint{
			x: mapgenRoomFloat(room.bounds[mapgenBoundMinX]),
			y: mapgenRoomFloat(room.bounds[edge.yBound]),
		}
		corner(&point, edge.leftDirection)
		point.x = mapgenDecorFloat(addX87Float32MemoryAndStore(float32(point.x), cellSize))
		strip(&point, legacyInt32(room.cellDimensions[0]-1), 0)

		point = mapgenWaypointPoint{
			x: mapgenRoomFloat(room.bounds[mapgenBoundMaxX]),
			y: mapgenRoomFloat(room.bounds[edge.yBound]),
		}
		corner(&point, edge.rightDirection)
	}
	for _, xBound := range [...]int{mapgenBoundMinX, mapgenBoundMaxX} {
		top := float32(mapgenRoomFloat(room.bounds[mapgenBoundMinY]))
		point := mapgenWaypointPoint{
			x: mapgenRoomFloat(room.bounds[xBound]),
			y: mapgenDecorFloat(addX87Float32MemoryAndStore(top, cellSize)),
		}
		strip(&point, legacyInt32(room.cellDimensions[1]-1), 1)
	}
}

func mapgenAdjacentRoomEdge(room, neighbor *mapgenRoomGeometry, direction legacyInt32) (start [2]mapgenDecorFloat, axis int, far bool) {
	axis = int(direction / 2)
	cross := 1 - axis
	edge := cross
	far = direction == 1 || direction == 2
	if far {
		edge += 2
	}

	start[cross] = mapgenRoomFloat(room.bounds[edge])
	start[axis] = mapgenRoomFloat(room.bounds[axis])
	if candidate := mapgenRoomFloat(neighbor.bounds[axis]); candidate >= start[axis] {
		start[axis] = candidate
	}
	return start, axis, far
}

func mapgenReserveAdjacent(raw, other *mapgenDecorByte, direction legacyInt32) legacyInt32 {
	if raw == nil || other == nil {
		return 0
	}
	if direction < 0 || direction > 3 {
		return direction
	}
	room := (*mapgenRoomGeometry)(unsafe.Pointer(raw))
	neighbor := (*mapgenRoomGeometry)(unsafe.Pointer(other))
	start, axis, far := mapgenAdjacentRoomEdge(room, neighbor, direction)
	reserved := start
	if far {
		cross := 1 - axis
		reserved[cross] = mapgenDecorFloat(float64(reserved[cross]) - mapgenHallCellSize)
	}
	short := neighbor
	if room.cellDimensions[axis] < neighbor.cellDimensions[axis] {
		short = room
	}
	size := [2]mapgenDecorFloat{mapgenCellSize, mapgenCellSize}
	size[axis] = mapgenRoomFloat(short.dimensions[axis])
	addMapgenOccupiedRect(unsafe.Pointer(raw), (*types.Pointf)(unsafe.Pointer(&reserved)), float32(size[0]), float32(size[1]))

	middle := start
	middle[axis] = mapgenDecorFloat(float64(middle[axis]) + mapgenHallCellSize)
	mapgenRemoveWallStrip((*mapgenWaypointPoint)(unsafe.Pointer(&middle)), legacyInt32(short.cellDimensions[axis]-1), axis)
	mapgenWallJunction(&start[0])

	end := start
	end[axis] = mapgenRoomFloat(room.bounds[axis+2])
	if candidate := mapgenRoomFloat(neighbor.bounds[axis+2]); candidate <= end[axis] {
		end[axis] = candidate
	}
	return mapgenWallJunction(&end[0])
}

func mapgenPlaceDoorObject(position *mapgenWaypointPoint, direction legacyInt32) {
	if object := spawnMapgenObject((*mapgenWorldPoint)(unsafe.Pointer(position))); object != nil {
		orientMapgenObject(object, int32(direction))
	}
}

func mapgenPlaceRoomDoor(raw *mapgenDecorByte, point *mapgenWaypointPoint, span legacyInt32, axis int, double bool) legacyInt32 {
	if raw == nil {
		return 0
	}
	room := (*mapgenRankedRoom)(unsafe.Pointer(raw))
	definition := mapgenResolveDecorDefinition(room.decor)
	if definition == nil {
		return 0
	}
	name := &definition.door_name[0]
	if double {
		name = &definition.double_door_name[0]
	}
	if *name == 0 {
		return 0
	}

	mapgenPlaceWallStrip(point, span+1, axis)
	coordinates := *(*[2]mapgenDecorFloat)(unsafe.Pointer(point))
	coordinates[axis] = mapgenDecorFloat(float64(span/2)*mapgenHallCellSize + float64(coordinates[axis]))
	position := (*mapgenWaypointPoint)(unsafe.Pointer(&coordinates))
	removeMapgenWall(position)
	if double {
		coordinates[axis] += mapgenCellSize
		removeMapgenWall(position)
		coordinates[axis] -= 48.790367
	} else {
		coordinates[axis] -= 16.263456
	}

	directions := [...][2]legacyInt32{{5, 3}, {7, 1}}[axis]
	selectMapgenObjectType(mapgenDecorString(name))
	mapgenPlaceDoorObject(position, directions[0])
	if double {
		coordinates[axis] += 65.053825
		mapgenPlaceDoorObject(position, directions[1])
	}
	return 1
}

func mapgenPlaceDoorBetweenRooms(raw, other *mapgenDecorByte, direction legacyInt32) {
	if raw == nil || other == nil || direction < 0 || direction > 3 {
		return
	}
	room := (*mapgenRoomGeometry)(unsafe.Pointer(raw))
	neighbor := (*mapgenRoomGeometry)(unsafe.Pointer(other))
	start, axis, _ := mapgenAdjacentRoomEdge(room, neighbor, direction)
	span := legacyInt32(min(room.cellDimensions[axis], neighbor.cellDimensions[axis]))
	if span < 2 {
		return
	}
	point := (*mapgenWaypointPoint)(unsafe.Pointer(&start))
	if span == 2 || mapgenPlaceRoomDoor(raw, point, span, axis, true) == 0 {
		mapgenPlaceRoomDoor(raw, point, span, axis, false)
	}
}

func generateMapgenRoomDoors(theme, room *mapgenDecorByte) {
	if theme == nil || room == nil {
		return
	}
	mapgenVisitRoomNeighbors(room, func(neighbor *mapgenDecorByte, direction legacyInt32) {
		mapgenPlaceDoorBetweenRooms(room, neighbor, direction)
	})
}
