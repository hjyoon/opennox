package legacy

import (
	"math"
	"runtime"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
)

func mapgenScanAdjacentPortals(room *mapgenRankedRoom, direction int,
	lookup func([2]int32) *mapgenRankedRoom,
	place func(*mapgenRankedRoom, int32, bool),
) {
	axis := direction / 2
	normal := 1 - axis
	length := int32(room.cellDimensions[axis])
	cell := [2]int32{int32(room.grid[0]), int32(room.grid[1])}
	if direction == 1 || direction == 2 {
		cell[normal] += int32(room.cellDimensions[normal])
	} else {
		cell[normal]--
	}
	var previous *mapgenRankedRoom
	var first, count int32
	for i := int32(0); i < length; i++ {
		current := lookup(cell)
		if current != nil && current == previous && current.flags&2 != 0 {
			count++
		}
		if current != previous || i == length-1 {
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

const mapgenPortalHalfCell = 16.263456

func mapgenReservePortalCells(room, neighbor *mapgenRankedRoom, point [2]mapgenDecorFloat, normal int, insideNegative bool) {
	const size = mapgenDecorFloat(mapgenHallCellSize)
	if insideNegative {
		point[normal] = mapgenDecorFloat(float64(point[normal]) - mapgenHallCellSize)
	}
	addMapgenOccupiedRect(unsafe.Pointer(room), (*types.Pointf)(unsafe.Pointer(&point)), float32(size), float32(size))
	if mapgenIsHall(uint32(neighbor.kind)) {
		side := -mapgenHallCellSize
		if insideNegative {
			side = mapgenHallCellSize
		}
		point[normal] = mapgenDecorFloat(float64(point[normal]) + side)
		addMapgenOccupiedRect(unsafe.Pointer(neighbor), (*types.Pointf)(unsafe.Pointer(&point)), float32(size), float32(size))
	}
}

func mapgenPlaceAdjacentPortal(room, neighbor *mapgenRankedRoom, direction int, midpoint int32, double bool) {
	axis := direction / 2
	normal := 1 - axis
	insideNegative := direction == 1 || direction == 2
	bounds := *(*[4]mapgenDecorFloat)(unsafe.Pointer(&room.bounds))
	alignedBase := float64(bounds[axis])
	aligned := float64(float64(midpoint)*mapgenHallCellSize) + alignedBase
	if runtime.GOARCH == "arm64" {
		aligned = math.FMA(float64(midpoint), mapgenHallCellSize, alignedBase)
	}
	var point [2]mapgenDecorFloat
	point[axis] = mapgenDecorFloat(aligned)
	point[normal] = bounds[normal]
	if insideNegative {
		point[normal] = bounds[normal+2]
	}
	position := (*mapgenWaypointPoint)(unsafe.Pointer(&point))
	removeMapgenWall(position)
	point[axis] = mapgenDecorFloat(float64(point[axis]) - mapgenPortalHalfCell)
	baseName := "ArchedDoor"
	if double {
		baseName = "ArchedHalfDoor"
	}
	orientations := [...][2]legacyInt32{{5, 3}, {7, 1}}[axis]
	selectMapgenObjectType(baseName)
	mapgenPlaceDoorObject(position, orientations[0])
	mapgenReservePortalCells(room, neighbor, point, normal, insideNegative)

	center := float64(point[axis]) + mapgenPortalHalfCell
	if double {
		point[axis] = mapgenDecorFloat(center + mapgenHallCellSize)
		removeMapgenWall(position)
		point[axis] = mapgenDecorFloat(float64(point[axis]) + mapgenPortalHalfCell)
		selectMapgenObjectType(baseName)
		mapgenPlaceDoorObject(position, orientations[1])
		point[axis] = mapgenDecorFloat(float64(point[axis]) - mapgenHallCellSize)
		mapgenReservePortalCells(room, neighbor, point, normal, insideNegative)
		center = float64(point[axis])
	}

	near, far := point, point
	near[axis], far[axis] = mapgenDecorFloat(center), mapgenDecorFloat(center)
	near[normal] = mapgenDecorFloat(float64(point[normal]) - mapgenHallCellSize)
	far[normal] = mapgenDecorFloat(float64(point[normal]) + mapgenHallCellSize)
	lower, upper := (*mapgenWaypointPoint)(unsafe.Pointer(&near)), (*mapgenWaypointPoint)(unsafe.Pointer(&far))
	ensureMapgenWaypoint(lower)
	ensureMapgenWaypoint(upper)
	linkMapgenWaypointPositions(lower, upper)
	linkMapgenWaypointPositions(upper, lower)

	current, adjacent := upper, lower
	if insideNegative {
		current, adjacent = lower, upper
	}
	rawRoom, rawNeighbor := (*mapgenDecorByte)(unsafe.Pointer(room)), (*mapgenDecorByte)(unsafe.Pointer(neighbor))
	addMapgenRoomPoint(rawRoom, current)
	if neighbor.kind == 1 {
		addMapgenRoomPoint(rawNeighbor, adjacent)
	}
	mapgenLinkRoom(rawRoom, rawNeighbor, legacyInt32(direction))
	mapgenLinkRoom(rawNeighbor, rawRoom, mapgenReverseHallDirection(legacyInt32(direction)))
}

func placeMapgenAdjacentPortals() {
	for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
		room := (*mapgenRankedRoom)(unsafe.Pointer(node))
		if room.kind != 1 {
			continue
		}
		setMapgenProgress(0x9c)
		links := (*mapgenRoomLinkRecord)(unsafe.Pointer(room))
		for direction := range links.counts {
			if links.counts[direction] != 0 ||
				rollMapgenRange(1, 100) > legacyInt32(memmap.Int32(0x5D4594, 1549848)) {
				continue
			}
			mapgenScanAdjacentPortals(room, direction, func(cell [2]int32) *mapgenRankedRoom {
				return (*mapgenRankedRoom)(mapgenRoomAtCell(cell[0], cell[1]))
			}, func(neighbor *mapgenRankedRoom, midpoint int32, double bool) {
				mapgenPlaceAdjacentPortal(room, neighbor, direction, midpoint, double)
			})
		}
	}
}

func mapgenRoomAtCell(x, y int32) unsafe.Pointer {
	cell := mapgenCurrentGrid().at(x, y)
	if cell == nil || cell.room == 0 {
		return nil
	}
	return resolveMapgenPointer(uintptr(cell.room))
}
