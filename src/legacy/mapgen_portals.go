package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func mapgenScanAdjacentPortals(room *mapgenRoomRecord, direction int,
	lookup func([2]int32) *mapgenRoomRecord,
	place func(*mapgenRoomRecord, int32, bool),
) {
	axis := direction / 2
	normal := 1 - axis
	cell := [2]int32{int32(room.grid[0]), int32(room.grid[1])}
	if direction == 1 || direction == 2 {
		cell[normal] += int32(room.cellDimensions[normal])
	} else {
		cell[normal]--
	}
	var previous *mapgenRoomRecord
	var first, count int32
	// 004D4790 reads the signed edge length after each grid lookup and placement.
	for i := int32(0); i < int32(room.cellDimensions[axis]); i++ {
		current := lookup(cell)
		if current != nil && current == previous && current.flags&2 != 0 {
			count++
		}
		if current != previous || i == int32(room.cellDimensions[axis])-1 {
			if previous != nil && count >= 3 {
				place(previous, (first+i)/2, count >= 4)
			}
			first, count = i, 1
			previous = current
			if current != nil && current.kind == 1 && (direction == 1 || direction == 3) {
				previous = nil
			}
		}
		cell[axis]++
	}
}

type mapgenPortalPlacementAccess struct {
	removeWall     func(*mapgenWaypointPoint) legacyInt32
	selectObject   func(string)
	placeObject    func(*mapgenWaypointPoint, legacyInt32)
	reserve        func(*mapgenRoomRecord, *types.Pointf, float32, float32)
	ensureWaypoint func(*mapgenWaypointPoint) *server.Waypoint
	linkWaypoints  func(*mapgenWaypointPoint, *mapgenWaypointPoint) bool
	addRoomPoint   func(*mapgenRoomRecord, *mapgenWaypointPoint)
	linkRooms      func(*mapgenRoomRecord, *mapgenRoomRecord, legacyInt32)
}

func mapgenReservePortalCells(room, neighbor *mapgenRoomRecord, point mapgenWaypointPoint, normal int, insideNegative bool,
	reserve func(*mapgenRoomRecord, *types.Pointf, float32, float32)) {
	const cellSize = float32(mapgenCellSize)
	at := types.Pointf{X: float32(point.x), Y: float32(point.y)}
	across := [...]*float32{&at.X, &at.Y}[normal]
	if insideNegative {
		*across = subX87Float32MemoryAndStore(*across, cellSize)
	}
	reserve(room, &at, cellSize, cellSize)
	if !mapgenIsHall(uint32(neighbor.kind)) {
		return
	}
	// Shift the stored reservation coordinate for the neighboring hallway.
	if insideNegative {
		*across = addX87Float32MemoryAndStore(*across, cellSize)
	} else {
		*across = subX87Float32MemoryAndStore(*across, cellSize)
	}
	reserve(neighbor, &at, cellSize, cellSize)
}

func mapgenPlaceAdjacentPortal(room, neighbor *mapgenRoomRecord, direction int, midpoint int32, double bool, access mapgenPortalPlacementAccess) {
	const (
		cellSize = float32(mapgenCellSize)
		halfCell = cellSize / 2 // 00583B9C
	)
	axis := direction / 2
	normal := 1 - axis
	insideNegative := direction == 1 || direction == 2
	bound := normal
	if insideNegative {
		bound += mapgenBoundMaxX
	}
	var position mapgenWaypointPoint
	coordinates := [...]*mapgenDecorFloat{&position.x, &position.y}
	along, across := coordinates[axis], coordinates[normal]
	*across = mapgenRoomFloat(room.bounds[bound])
	distance := mulFloat64TowardZero(float64(midpoint), mapgenCellSize)
	start := float32(mapgenRoomFloat(room.bounds[axis]))
	*along = mapgenDecorFloat(storeFloat32TowardZero(addX87Float32Memory(distance, start)))
	access.removeWall(&position)
	*along = mapgenDecorFloat(subX87Float32MemoryAndStore(float32(*along), halfCell))
	baseName := "ArchedDoor"
	if double {
		baseName = "ArchedHalfDoor"
	}
	orientations := [...][2]legacyInt32{{5, 3}, {7, 1}}[axis]
	access.selectObject(baseName)
	access.placeObject(&position, orientations[0])
	mapgenReservePortalCells(room, neighbor, position, normal, insideNegative, access.reserve)

	center := addX87Float32Memory(loadX87Float32(float32(*along)), halfCell)
	waypointAcross := float32(*across)
	if double {
		// The x87 paths at 004D4995 and 004D4D0D retain the half-cell sum
		// until they add a full cell and store the next wall position.
		*along = mapgenDecorFloat(storeFloat32TowardZero(addX87Float32Memory(center, cellSize)))
		access.removeWall(&position)
		*along = mapgenDecorFloat(addX87Float32MemoryAndStore(float32(*along), halfCell))
		access.selectObject(baseName)
		access.placeObject(&position, orientations[1])
		*along = mapgenDecorFloat(subX87Float32MemoryAndStore(float32(*along), cellSize))
		center = loadX87Float32(float32(*along))
		waypointAcross = float32(*across)
		mapgenReservePortalCells(room, neighbor, position, normal, insideNegative, access.reserve)
	}

	waypointAlong := mapgenDecorFloat(storeFloat32TowardZero(center))
	lower := mapgenWaypointPoint{x: waypointAlong, y: mapgenDecorFloat(subX87Float32MemoryAndStore(waypointAcross, cellSize))}
	upper := mapgenWaypointPoint{x: waypointAlong, y: mapgenDecorFloat(addX87Float32MemoryAndStore(waypointAcross, cellSize))}
	if axis == 1 {
		lower.x, lower.y = lower.y, lower.x
		upper.x, upper.y = upper.y, upper.x
	}
	access.ensureWaypoint(&lower)
	access.ensureWaypoint(&upper)
	access.linkWaypoints(&lower, &upper)
	access.linkWaypoints(&upper, &lower)

	current, adjacent := &upper, &lower
	if insideNegative {
		current, adjacent = &lower, &upper
	}
	access.addRoomPoint(room, current)
	if neighbor.kind == 1 {
		access.addRoomPoint(neighbor, adjacent)
	}
	access.linkRooms(room, neighbor, legacyInt32(direction))
	access.linkRooms(neighbor, room, mapgenReverseHallDirection(legacyInt32(direction)))
}

type mapgenPortalScanAccess struct {
	progress  func(byte)
	roll      func(legacyInt32, legacyInt32) legacyInt32
	threshold func() legacyInt32
	lookup    func([2]int32) *mapgenRoomRecord
	placement mapgenPortalPlacementAccess
}

func mapgenWalkRoomPortals(room *mapgenRoomRecord, access mapgenPortalScanAccess) {
	if room.kind != 1 {
		return
	}
	access.progress(0x9c)
	for direction := range room.counts {
		if room.counts[direction] != 0 || access.roll(1, 100) > access.threshold() {
			continue
		}
		mapgenScanAdjacentPortals(room, direction, access.lookup, func(neighbor *mapgenRoomRecord, midpoint int32, double bool) {
			mapgenPlaceAdjacentPortal(room, neighbor, direction, midpoint, double, access.placement)
		})
	}
}

func placeMapgenAdjacentPortals(world *server.Server) {
	placement := mapgenPortalPlacementAccess{
		removeWall:   func(point *mapgenWaypointPoint) legacyInt32 { return removeMapgenWall(point, world) },
		selectObject: func(name string) { selectMapgenObjectType(name, world) },
		placeObject: func(point *mapgenWaypointPoint, direction legacyInt32) {
			mapgenPlaceDoorObject(point, direction, world)
		},
		reserve: func(room *mapgenRoomRecord, point *types.Pointf, width, height float32) {
			addMapgenOccupiedRect(room, point, width, height)
		},
		ensureWaypoint: func(point *mapgenWaypointPoint) *server.Waypoint { return ensureMapgenWaypoint_522C80(point, world) },
		linkWaypoints:  func(from, to *mapgenWaypointPoint) bool { return linkMapgenWaypointPositions_51D3F0(from, to, world) },
		addRoomPoint: func(room *mapgenRoomRecord, point *mapgenWaypointPoint) {
			addMapgenRoomPoint_522CA0(room, point)
		},
		linkRooms: func(room, neighbor *mapgenRoomRecord, direction legacyInt32) {
			mapgenAddRoomLink(room, neighbor, int(direction), mapgenRoomToken)
		},
	}
	scan := mapgenPortalScanAccess{
		progress: setMapgenProgress,
		roll:     rollMapgenRange,
		threshold: func() legacyInt32 {
			// 004D47E4 reads this field after drawing for each open direction.
			return legacyInt32(activeMapgenThemeAlgorithm_74EB78().adjacentPortalRate)
		},
		lookup: func(cell [2]int32) *mapgenRoomRecord {
			return (*mapgenRoomRecord)(mapgenRoomAtCell(cell[0], cell[1]))
		},
		placement: placement,
	}
	for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node) {
		mapgenWalkRoomPortals(node, scan)
	}
}

func mapgenRoomAtCell(x, y int32) unsafe.Pointer {
	cell := mapgenGridCellAt_520E60(x, y)
	if cell == nil || cell.room == 0 {
		return nil
	}
	return resolveMapgenPointer(uintptr(cell.room))
}
