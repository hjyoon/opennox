package legacy

import (
	"math"
	"unsafe"
)

func mapgenHallMidpoint(first, last legacyUint32) mapgenDecorFloat {
	sum := float32(math.Float32frombits(uint32(last)) + math.Float32frombits(uint32(first)))
	return mapgenDecorFloat(float64(sum) * 0.5)
}

func mapgenHallPointOnEdge(room *mapgenDecorByte, point *mapgenWaypointPoint, far bool) legacyInt32 {
	result := legacyInt32(registerMapgenPointer(unsafe.Pointer(room)))
	if room == nil || point == nil {
		return result
	}
	hall := (*mapgenRoomGeometry)(unsafe.Pointer(room))
	switch hall.kind {
	case 2, 3:
		edge := 1
		if far && hall.kind == 2 || !far && hall.kind == 3 {
			edge = 3
		}
		point.field_0 = mapgenHallMidpoint(hall.bounds[0], hall.bounds[2])
		point.field_4 = mapgenDecorFloat(math.Float32frombits(uint32(hall.bounds[edge])))
		if hall.kind == 2 {
			result = legacyInt32(hall.bounds[edge])
		}
	case 4, 5:
		edge := 0
		if far && hall.kind == 5 || !far && hall.kind == 4 {
			edge = 2
		}
		point.field_0 = mapgenDecorFloat(math.Float32frombits(uint32(hall.bounds[edge])))
		point.field_4 = mapgenHallMidpoint(hall.bounds[1], hall.bounds[3])
		result = legacyInt32(hall.bounds[edge])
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
		point.field_0 = mapgenHallMidpoint(hall.bounds[0], hall.bounds[2])
		point.field_4 = mapgenHallMidpoint(hall.bounds[1], hall.bounds[3])
		return
	}

	bound := func(index int) float64 { return float64(math.Float32frombits(uint32(hall.bounds[index]))) }
	width := func(index int) float64 { return float64(math.Float32frombits(uint32(hall.dimensions[index]))) }
	switch hall.kind {
	case 2:
		point.field_0 = mapgenHallMidpoint(hall.bounds[0], hall.bounds[2])
		point.field_4 = mapgenDecorFloat(bound(1) + width(0)*0.5)
	case 3:
		point.field_0 = mapgenHallMidpoint(hall.bounds[0], hall.bounds[2])
		point.field_4 = mapgenDecorFloat(bound(3) - width(0)*0.5)
	case 4:
		point.field_0 = mapgenDecorFloat(bound(2) - width(1)*0.5)
		point.field_4 = mapgenHallMidpoint(hall.bounds[1], hall.bounds[3])
	case 5:
		point.field_0 = mapgenDecorFloat(bound(0) + width(1)*0.5)
		point.field_4 = mapgenHallMidpoint(hall.bounds[1], hall.bounds[3])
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
