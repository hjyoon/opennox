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
	axis, across := 0, 1
	if hall.kind == 2 || hall.kind == 3 {
		axis, across = 1, 0
	}
	asFloat := func(bits legacyUint32) float64 { return float64(math.Float32frombits(uint32(bits))) }
	if asFloat(hall.bounds[across]) < asFloat(target.bounds[across]) ||
		asFloat(hall.bounds[across+2]) > asFloat(target.bounds[across+2]) {
		return false
	}
	pos := asFloat(hall.position[axis])
	minimum, maximum := asFloat(target.bounds[axis]), asFloat(target.bounds[axis+2])
	for hall.cellDimensions[axis] > 1 {
		size := asFloat(hall.dimensions[axis]) - mapgenHallCellSize
		hall.cellDimensions[axis]--
		hall.dimensions[axis] = legacyUint32(math.Float32bits(float32(size)))
		var keepShrinking bool
		switch hall.kind {
		case 2, 5:
			pos += mapgenHallCellSize
			keepShrinking = pos+0.1 <= maximum
		case 3:
			keepShrinking = !(size+pos-0.1 < minimum)
		case 4:
			keepShrinking = size+pos-0.1 >= minimum
		}
		if !keepShrinking {
			break
		}
	}
	newPos := hall.position
	newPos[axis] = legacyUint32(math.Float32bits(float32(pos)))
	setMapgenRoomPosBits((*legacyUint32)(unsafe.Pointer(hall)), (*mapgenWaypointPoint)(unsafe.Pointer(&newPos[0])))
	return true
}

func mapgenAdjustHall(room *mapgenDecorByte, target *mapgenDecorFloat) legacyInt32 {
	if room == nil || target == nil {
		return 0
	}
	hall := (*mapgenRoomGeometry)(unsafe.Pointer(room))
	if mapgenIsHall(uint32(hall.kind)) && !mapgenShortenHall(hall, (*mapgenRoomGeometry)(unsafe.Pointer(target))) {
		return 0
	}
	return legacyInt32(bool2int(findMapgenRoomAt(room) == nil))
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
