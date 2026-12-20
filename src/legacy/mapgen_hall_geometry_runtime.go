package legacy

import (
	"math"
	"unsafe"
)

func mapgenHallMidpoint(first, last legacyUint32) mapgenDecorFloat {
	sum := addX87Float32Memory(loadX87Float32(float32(mapgenRoomFloat(last))), float32(mapgenRoomFloat(first)))
	return mapgenDecorFloat(storeFloat32TowardZero(sum * 0.5))
}

func mapgenHallHalfWidthOffset(edge, width legacyUint32, subtract bool) mapgenDecorFloat {
	halfWidth := loadX87Float32(float32(mapgenRoomFloat(width))) * 0.5
	// FSUBR preserves the input NaN's sign.
	if subtract && !math.IsNaN(halfWidth) {
		halfWidth = -halfWidth
	}
	return mapgenDecorFloat(storeFloat32TowardZero(addX87Float32Memory(halfWidth, float32(mapgenRoomFloat(edge)))))
}

// GAME.EXE 00523C30 and 00523CB0 return an edge word only for hall kind 2.
func mapgenHallPointOnEdge(room *mapgenDecorByte, point *mapgenWaypointPoint, far bool) legacyInt32 {
	result := legacyInt32(registerMapgenPointer(unsafe.Pointer(room)))
	if room == nil || point == nil {
		return result
	}
	hall := (*mapgenRoomGeometry)(unsafe.Pointer(room))
	switch hall.kind {
	case 2, 3:
		edge := mapgenBoundMinY
		if far && hall.kind == 2 || !far && hall.kind == 3 {
			edge = mapgenBoundMaxY
		}
		point.x = mapgenHallMidpoint(hall.bounds[mapgenBoundMinX], hall.bounds[mapgenBoundMaxX])
		edgeBits := hall.bounds[edge]
		point.y = mapgenRoomFloat(edgeBits)
		if hall.kind == 2 {
			return legacyInt32(edgeBits)
		}
	case 4, 5:
		edge := mapgenBoundMinX
		if far && hall.kind == 5 || !far && hall.kind == 4 {
			edge = mapgenBoundMaxX
		}
		point.x = mapgenRoomFloat(hall.bounds[edge])
		point.y = mapgenHallMidpoint(hall.bounds[mapgenBoundMinY], hall.bounds[mapgenBoundMaxY])
	}
	return result
}

func mapgenHallPointCenter(hall *mapgenRoomGeometry, point *mapgenWaypointPoint) {
	links := (*mapgenRoomLinkRecord)(unsafe.Pointer(hall))
	direction := 2
	if hall.kind == 2 || hall.kind == 3 {
		direction = 0
	}
	first := mapgenResolveRoomLinkRecord(links.links[direction][0])
	second := mapgenResolveRoomLinkRecord(links.links[direction+1][0])
	if first != nil && second != nil && first.kind == 1 && second.kind == 1 {
		point.x = mapgenHallMidpoint(hall.bounds[mapgenBoundMinX], hall.bounds[mapgenBoundMaxX])
		point.y = mapgenHallMidpoint(hall.bounds[mapgenBoundMinY], hall.bounds[mapgenBoundMaxY])
		return
	}

	switch hall.kind {
	case 2:
		point.x = mapgenHallMidpoint(hall.bounds[mapgenBoundMinX], hall.bounds[mapgenBoundMaxX])
		point.y = mapgenHallHalfWidthOffset(hall.bounds[mapgenBoundMinY], hall.dimensions[0], false)
	case 3:
		point.x = mapgenHallMidpoint(hall.bounds[mapgenBoundMinX], hall.bounds[mapgenBoundMaxX])
		point.y = mapgenHallHalfWidthOffset(hall.bounds[mapgenBoundMaxY], hall.dimensions[0], true)
	case 4:
		point.x = mapgenHallHalfWidthOffset(hall.bounds[mapgenBoundMaxX], hall.dimensions[1], true)
		point.y = mapgenHallMidpoint(hall.bounds[mapgenBoundMinY], hall.bounds[mapgenBoundMaxY])
	case 5:
		point.x = mapgenHallHalfWidthOffset(hall.bounds[mapgenBoundMinX], hall.dimensions[1], false)
		point.y = mapgenHallMidpoint(hall.bounds[mapgenBoundMinY], hall.bounds[mapgenBoundMaxY])
	}
}

func mapgenShortenHall(hall, target *mapgenRoomGeometry) bool {
	const (
		cellSize  = float32(mapgenCellSize)
		tolerance = float32(0.1) // GAME.EXE 00583BB0
	)
	axis, across := 0, 1
	if hall.kind == 2 || hall.kind == 3 {
		axis, across = 1, 0
	}
	if !(mapgenRoomFloat(hall.bounds[across]) >= mapgenRoomFloat(target.bounds[across])) ||
		mapgenRoomFloat(hall.bounds[across+2]) > mapgenRoomFloat(target.bounds[across+2]) {
		return false
	}
	position := [2]float32{float32(mapgenRoomFloat(hall.position[0])), float32(mapgenRoomFloat(hall.position[1]))}
	minimum := float64(mapgenRoomFloat(target.bounds[axis]))
	maximum := float64(mapgenRoomFloat(target.bounds[axis+2]))
	moveOrigin := hall.kind == 2 || hall.kind == 5
	// The moving origin remains in an x87 register across iterations.
	origin := loadX87Float32(position[axis])
	for hall.cellDimensions[axis] > 1 {
		if moveOrigin {
			origin = addX87Float32Memory(origin, cellSize)
		}
		size := addX87Float32Memory(loadX87Float32(float32(mapgenRoomFloat(hall.dimensions[axis]))), -cellSize)
		hall.cellDimensions[axis]--
		hall.dimensions[axis] = legacyUint32(math.Float32bits(storeFloat32TowardZero(size)))
		if moveOrigin {
			if addX87Float32Memory(origin, tolerance) > maximum {
				break
			}
			continue
		}
		// The other two directions compare the extent still on the x87 stack.
		end := addX87Float32Memory(size, position[axis])
		if !(addX87Float32Memory(end, -tolerance) >= minimum) {
			break
		}
	}
	if moveOrigin {
		position[axis] = storeFloat32TowardZero(origin)
	}
	setMapgenRoomPosition_521880(hall, &mapgenWaypointPoint{
		x: mapgenDecorFloat(position[0]),
		y: mapgenDecorFloat(position[1]),
	})
	return true
}

func mapgenAdjustHall(room, target *mapgenRoomGeometry) bool {
	if room == nil {
		return false
	}
	if mapgenIsHall(uint32(room.kind)) && (target == nil || !mapgenShortenHall(room, target)) {
		return false
	}
	return mapgenFindRoomOccupant(room, mapgenGridCellAt_520E60) == 0
}

func mapGenRoomOffset521B00(room, other *mapgenRoomGeometry, axis int, attach bool, roll func(int32, int32) int32) float64 {
	span := int32(room.cellDimensions[axis]) - int32(other.cellDimensions[axis])
	cells := roll(0, span)
	delta := mulFloat64TowardZero(float64(cells), mapgenCellSize)
	if attach {
		edge := math.Float32frombits(uint32(other.position[axis]))
		return addFloat64TowardZero(float64(edge), -delta)
	}
	edge := math.Float32frombits(uint32(room.position[axis]))
	return addFloat64TowardZero(delta, float64(edge))
}

func mapgenRoomOffset(room, other *mapgenDecorByte, axis int, attach bool) mapgenDecorFloat {
	value := mapGenRoomOffset521B00((*mapgenRoomGeometry)(unsafe.Pointer(room)),
		(*mapgenRoomGeometry)(unsafe.Pointer(other)), axis, attach, mapgenRandomRange)
	return mapgenDecorFloat(storeFloat32TowardZero(value))
}
