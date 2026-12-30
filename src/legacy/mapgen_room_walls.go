package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func mapgenRoomFloat(bits legacyUint32) mapgenDecorFloat {
	return mapgenDecorFloat(math.Float32frombits(uint32(bits)))
}

func mapgenPlaceRoomBoundary(room *mapgenRoomGeometry, world *server.Server) {
	mapgenWalkRoomBoundary(room, func(point *mapgenWaypointPoint, direction legacyInt32) {
		selectMapgenWallDirection_526D50(direction, world)
		placeMapgenWall_526E60(&point.x, world)
	}, func(point *mapgenWaypointPoint, count legacyInt32, axis int) {
		if axis == 0 {
			placeMapgenHorizontalWallStrip_524500(point, count, world)
		} else {
			placeMapgenVerticalWallStrip_524550(point, count, world)
		}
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

func mapgenAdjacentRoomEdge(room, neighbor *mapgenRoomGeometry, direction legacyInt32) (start [2]mapgenDecorFloat, axis, crossBound int) {
	axis = int(direction / 2)
	crossAxis := 1 - axis
	crossBound = crossAxis
	if direction == 1 || direction == 2 {
		crossBound += mapgenBoundMaxX
	}

	start[crossAxis] = mapgenRoomFloat(room.bounds[crossBound])
	near := float32(mapgenRoomFloat(room.bounds[axis]))
	if candidate := float32(mapgenRoomFloat(neighbor.bounds[axis])); candidate >= near {
		near = candidate
	}
	// 00524FB0 and 00525570 copy the cross bound as a DWORD and the
	// selected near bound through FLD/FSTPS.
	start[axis] = mapgenDecorFloat(loadX87Float32(near))
	return start, axis, crossBound
}

func mapgenReserveAdjacent(room, neighbor *mapgenRoomRecord, direction legacyInt32, world *server.Server) legacyInt32 {
	if room == nil || neighbor == nil {
		return 0
	}
	return mapgenWalkAdjacentReservation(&room.mapgenRoomGeometry, &neighbor.mapgenRoomGeometry, direction,
		func(point *mapgenWaypointPoint, width, height float32) {
			at := types.Pointf{X: float32(point.x), Y: float32(point.y)}
			addMapgenOccupiedRect(room, &at, width, height)
		}, func(point *mapgenWaypointPoint, count legacyInt32, axis int) {
			if axis == 0 {
				removeMapgenHorizontalWallStrip_525330(point, count, world)
			} else {
				removeMapgenVerticalWallStrip_525370(point, count, world)
			}
		}, func(point *mapgenWaypointPoint) legacyInt32 {
			return mapgenWallJunction_5253B0(point, world)
		})
}

func mapgenWalkAdjacentReservation(room, neighbor *mapgenRoomGeometry, direction legacyInt32,
	reserve func(*mapgenWaypointPoint, float32, float32), removeStrip func(*mapgenWaypointPoint, legacyInt32, int),
	junction func(*mapgenWaypointPoint) legacyInt32) legacyInt32 {
	if direction < 0 || direction > 3 {
		return direction
	}
	const cellSize = float32(mapgenCellSize)
	start, axis, crossBound := mapgenAdjacentRoomEdge(room, neighbor, direction)
	crossAxis := 1 - axis
	reserved := start
	if crossBound >= mapgenBoundMaxX {
		reserved[crossAxis] = mapgenDecorFloat(subX87Float32MemoryAndStore(float32(reserved[crossAxis]), cellSize))
	}
	short := neighbor
	if room.cellDimensions[axis] < neighbor.cellDimensions[axis] {
		short = room
	}
	size := [2]mapgenDecorFloat{mapgenCellSize, mapgenCellSize}
	size[axis] = mapgenRoomFloat(short.dimensions[axis])
	span := legacyInt32(short.cellDimensions[axis])
	reserve(&mapgenWaypointPoint{x: reserved[0], y: reserved[1]}, float32(size[0]), float32(size[1]))

	middle := start
	middle[axis] = mapgenDecorFloat(addX87Float32MemoryAndStore(float32(middle[axis]), cellSize))
	removeStrip(&mapgenWaypointPoint{x: middle[0], y: middle[1]}, span-1, axis)
	junction(&mapgenWaypointPoint{x: start[0], y: start[1]})

	// Read the live cross bound and both upper bounds after the first junction.
	// The x87 compare selects the neighbor when the upper bounds are equal or unordered.
	upper := float32(mapgenRoomFloat(room.bounds[axis+mapgenBoundMaxX]))
	if candidate := float32(mapgenRoomFloat(neighbor.bounds[axis+mapgenBoundMaxX])); !(candidate > upper) {
		upper = candidate
	}
	var end [2]mapgenDecorFloat
	end[axis] = mapgenDecorFloat(loadX87Float32(upper))
	end[crossAxis] = mapgenRoomFloat(room.bounds[crossBound])
	return junction(&mapgenWaypointPoint{x: end[0], y: end[1]})
}

func mapgenPlaceDoorObject(position *mapgenWaypointPoint, direction legacyInt32, world *server.Server) {
	if object := spawnMapgenObject((*mapgenWorldPoint)(unsafe.Pointer(position)), world); object != nil {
		orientMapgenObject(object, int32(direction))
	}
}

type mapgenDoorPlacementAccess struct {
	name         func() *mapgenDecorChar
	placeStrip   func(*mapgenWaypointPoint, legacyInt32, int) legacyInt32
	removeWall   func(*mapgenWaypointPoint) legacyInt32
	selectObject func(string)
	placeObject  func(*mapgenWaypointPoint, legacyInt32)
}

func mapgenPlaceRoomDoor(room *mapgenRoomRecord, point *mapgenWaypointPoint, span legacyInt32, axis int, double bool, world *server.Server) legacyInt32 {
	if room == nil {
		return 0
	}
	return mapgenPlaceDecoratedDoor(point, span, axis, double, mapgenDoorPlacementAccess{
		name: func() *mapgenDecorChar {
			definition := mapgenResolveDecorDefinition(room.decor)
			if definition == nil {
				return nil
			}
			if double {
				return &definition.double_door_name[0]
			}
			return &definition.door_name[0]
		},
		placeStrip: func(point *mapgenWaypointPoint, count legacyInt32, axis int) legacyInt32 {
			return mapgenPlaceWallStrip(point, count, axis, world)
		},
		removeWall:   func(point *mapgenWaypointPoint) legacyInt32 { return removeMapgenWall_527030(point, world) },
		selectObject: func(name string) { selectMapgenObjectTypeByName_527940(name, world) },
		placeObject: func(point *mapgenWaypointPoint, direction legacyInt32) {
			mapgenPlaceDoorObject(point, direction, world)
		},
	})
}

func mapgenPlaceDecoratedDoor(point *mapgenWaypointPoint, span legacyInt32, axis int, double bool, access mapgenDoorPlacementAccess) legacyInt32 {
	name := access.name()
	if name == nil || *name == 0 {
		return 0
	}

	const (
		cellSize        = float32(mapgenCellSize)
		singleDoorInset = cellSize / 2  // 00583B9C
		doubleDoorInset = 0x1.8652acp+5 // 00583D1C
		doorPairSpacing = 2 * cellSize  // 00583D18
	)
	// GAME.EXE 00525690 through 005259BC keep the product in x87 precision
	// until storing the wall coordinate. Each later shift reads the stored coordinate.
	access.placeStrip(point, span+1, axis)
	position := *point
	coordinate := [...]*mapgenDecorFloat{&position.x, &position.y}[axis]
	distance := mulFloat64TowardZero(float64(span/2), mapgenCellSize)
	*coordinate = mapgenDecorFloat(storeFloat32TowardZero(addX87Float32Memory(distance, float32(*coordinate))))
	access.removeWall(&position)
	inset := singleDoorInset
	if double {
		*coordinate = mapgenDecorFloat(addX87Float32MemoryAndStore(float32(*coordinate), cellSize))
		access.removeWall(&position)
		inset = doubleDoorInset
	}
	*coordinate = mapgenDecorFloat(subX87Float32MemoryAndStore(float32(*coordinate), inset))

	directions := [...][2]legacyInt32{{5, 3}, {7, 1}}[axis]
	// The original re-reads the room's decor pointer after removing the wall.
	if current := access.name(); current != nil {
		name = current
	}
	access.selectObject(mapgenDecorString(name))
	access.placeObject(&position, directions[0])
	if double {
		*coordinate = mapgenDecorFloat(addX87Float32MemoryAndStore(float32(*coordinate), doorPairSpacing))
		access.placeObject(&position, directions[1])
	}
	return 1
}

func mapgenPlaceDoorBetweenRooms(room, neighbor *mapgenRoomRecord, direction legacyInt32, world *server.Server) {
	if room == nil || neighbor == nil {
		return
	}
	mapgenWalkAdjacentDoor(&room.mapgenRoomGeometry, &neighbor.mapgenRoomGeometry, direction, func(point *mapgenWaypointPoint, span legacyInt32, axis int, double bool) legacyInt32 {
		return mapgenPlaceRoomDoor(room, point, span, axis, double, world)
	})
}

func mapgenWalkAdjacentDoor(room, neighbor *mapgenRoomGeometry, direction legacyInt32,
	place func(*mapgenWaypointPoint, legacyInt32, int, bool) legacyInt32) {
	if direction < 0 || direction > 3 {
		return
	}
	start, axis, _ := mapgenAdjacentRoomEdge(room, neighbor, direction)
	span := legacyInt32(min(room.cellDimensions[axis], neighbor.cellDimensions[axis]))
	if span < 2 {
		return
	}
	point := mapgenWaypointPoint{x: start[0], y: start[1]}
	if span == 2 || place(&point, span, axis, true) == 0 {
		place(&point, span, axis, false)
	}
}

func generateMapgenRoomDoors_525510(theme *mapgenThemeRecord, room *mapgenRoomRecord, world *server.Server) {
	if theme == nil || room == nil {
		return
	}
	mapgenVisitRoomNeighbors(room, false, func(neighbor *mapgenRoomRecord, direction legacyInt32) {
		mapgenPlaceDoorBetweenRooms(room, neighbor, direction, world)
	})
}
