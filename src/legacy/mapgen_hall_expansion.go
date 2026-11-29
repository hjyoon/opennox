package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"unsafe"
)

func mapgenExpansionTheme() *mapgenDecorByte {
	return (*mapgenDecorByte)(memmap.PtrOff(0x5D4594, mapgenThemeOffset))
}

func mapgenExpansionGeometry(room *mapgenDecorByte) (position, dimensions [2]mapgenDecorFloat) {
	geometry := (*mapgenRoomGeometry)(unsafe.Pointer(room))
	position = *(*[2]mapgenDecorFloat)(unsafe.Pointer(&geometry.position))
	dimensions = *(*[2]mapgenDecorFloat)(unsafe.Pointer(&geometry.dimensions))
	return position, dimensions
}

func mapgenPositionBeyond(kind legacyUint32, parent, child *mapgenDecorByte) mapgenWaypointPoint {
	start, size := mapgenExpansionGeometry(parent)
	_, childSize := mapgenExpansionGeometry(child)
	point := mapgenWaypointPoint{field_0: start[0], field_4: start[1]}
	switch kind {
	case 2:
		point.field_4 -= childSize[1]
	case 3:
		point.field_4 += size[1]
	case 4:
		point.field_0 += size[0]
	case 5:
		point.field_0 -= childSize[0]
	}
	return point
}

func mapgenAlignEnd(origin, size, childSize mapgenDecorFloat) mapgenDecorFloat {
	if mapgenFloatEvalMethod > 0 {
		return mapgenDecorFloat(float64(origin) + float64(size) - float64(childSize))
	}
	return (origin + size) - childSize
}

func mapgenPositionAlongSide(kind legacyUint32, parent, hall *mapgenDecorByte, left bool) mapgenWaypointPoint {
	start, size := mapgenExpansionGeometry(parent)
	_, newSize := mapgenExpansionGeometry(hall)
	x, y := start[0], start[1]
	switch kind {
	case 2:
		x += size[0]
		if left {
			x = start[0] - newSize[0]
		}
	case 3:
		x += size[0]
		if !left {
			x = start[0] - newSize[0]
		}
		y = mapgenAlignEnd(y, size[1], newSize[1])
	case 4:
		x = mapgenAlignEnd(x, size[0], newSize[0])
		y += size[1]
		if left {
			y = start[1] - newSize[1]
		}
	case 5:
		y -= newSize[1]
		if left {
			y = start[1] + size[1]
		}
	}
	return mapgenWaypointPoint{field_0: x, field_4: y}
}

func mapgenFinishHall(hall, parent, avoid *mapgenDecorByte, depth, hallDepth, width legacyInt32, fromRoom bool) bool {
	raw := unsafe.Pointer(hall)
	existing := (*mapgenRankedRoom)(findMapgenRoomAt(hall))
	if existing != nil {
		validKind := existing.kind == 1
		if fromRoom {
			validKind = !mapgenIsHall(uint32(existing.kind))
		}
		if !validKind || existing.flags&2 != 0 || unsafe.Pointer(existing) == unsafe.Pointer(avoid) ||
			rollMapgenRange(1, 100) > legacyInt32(memmap.Int32(0x5D4594, mapgenThemeOffset+4*mapgenThemeMergeRateIndex)) ||
			mapgenAdjustHall(hall, (*mapgenDecorFloat)(unsafe.Pointer(existing))) == 0 {
			freeMapgenRoom(raw)
			return false
		}
		mapgenListRoom((*legacyUint32)(raw))
		direction := mapgenHallDirection(legacyInt32((*mapgenRoomGeometry)(raw).kind))
		mapgenLinkRoomBoth(hall, (*mapgenDecorByte)(unsafe.Pointer(existing)), direction)
		return true
	}

	mapgenListRoom((*legacyUint32)(raw))
	if fromRoom {
		avoid = parent
	}
	if mapgenExpandRoom(hall, depth, hallDepth, width, avoid) != 0 {
		return true
	}
	mapgenUnlistRoom(hall)
	freeMapgenRoom(raw)
	return false
}

func mapgenExpandOrdinaryRoom(room *mapgenDecorByte, depth, hallDepth, hallWidth legacyInt32, avoid *mapgenDecorByte) legacyInt32 {
	var available [4]bool
	anyDirection := false
	for dir := range available {
		available[dir] = mapgenHasTypeOneNeighbor(room, legacyInt32(dir)) == 0
		anyDirection = anyDirection || available[dir]
	}
	if !anyDirection {
		return 1
	}
	theme := mapgenExpansionTheme()
	direction := int(rollMapgenRange(0, 3))
	for attempts := 0; attempts < 8; {
		direction = (direction + 1) % len(available)
		if !available[direction] {
			continue
		}
		attempts++
		mean := memmap.Int32(0x5D4594, 1549808)
		spread := memmap.Int32(0x5D4594, 1549812)
		width := rollMapgenRange(legacyInt32(mean-spread), legacyInt32(mean+spread))
		kind := legacyUint32(direction + 2)
		hall := (*mapgenDecorByte)(unsafe.Pointer(makeMapgenHall(theme, legacyInt32(kind), width)))
		if hall == nil {
			return 0
		}
		positioned := mapgenPositionBeyond(kind, room, hall)
		parent := (*mapgenDecorByte)(unsafe.Pointer(room))
		child := (*mapgenDecorByte)(unsafe.Pointer(hall))
		if kind == 2 || kind == 3 {
			positioned.field_0 = mapgenRoomOffset(parent, child, 0, false)
		} else {
			positioned.field_4 = mapgenRoomOffset(parent, child, 1, false)
		}
		setMapgenRoomPosBits((*legacyUint32)(unsafe.Pointer(hall)), &positioned)
		if mapgenThemeContainsRoom(theme, hall) == 0 {
			freeMapgenRoom(unsafe.Pointer(hall))
			continue
		}
		edge := mapgenHallDirection(legacyInt32(kind))
		mapgenLinkRoom(hall, room, mapgenReverseHallDirection(edge))
		if mapgenFinishHall(hall, room, avoid, depth, 1, width, true) {
			mapgenLinkRoom(room, hall, edge)
		}
	}
	return 1
}

func mapgenGrowRoomAtHall(theme, hall *mapgenDecorByte, kind legacyUint32, depth legacyInt32) bool {
	for range 10 {
		room := (*mapgenDecorByte)(unsafe.Pointer(prepareMapgenRoomWords(theme)))
		if room == nil {
			return false
		}
		point := mapgenPositionBeyond(kind, hall, room)
		child := (*mapgenDecorByte)(unsafe.Pointer(room))
		parent := (*mapgenDecorByte)(unsafe.Pointer(hall))
		if kind == 2 || kind == 3 {
			point.field_0 = mapgenRoomOffset(child, parent, 0, true)
		} else {
			point.field_4 = mapgenRoomOffset(child, parent, 1, true)
		}
		raw := unsafe.Pointer(room)
		setMapgenRoomPosBits((*legacyUint32)(raw), &point)
		if mapgenRoomFitsTheme(theme, room) == 0 {
			freeMapgenRoom(raw)
			continue
		}
		mapgenListRoom((*legacyUint32)(raw))
		mapgenLinkRoomBoth(hall, room, mapgenHallDirection(legacyInt32(kind)))
		mapgenExpandRoom(room, depth, 0, 0, room)
		return true
	}
	return false
}

func mapgenExtendHall(theme, parent, hall, avoid *mapgenDecorByte, position mapgenWaypointPoint, backEdge, depth, hallDepth, width legacyInt32) bool {
	setMapgenRoomPosBits((*legacyUint32)(unsafe.Pointer(hall)), &position)
	mapgenLinkRoom(hall, parent, backEdge)
	if mapgenThemeContainsRoom(theme, hall) == 0 {
		freeMapgenRoom(unsafe.Pointer(hall))
		return false
	}
	if !mapgenFinishHall(hall, parent, avoid, depth, hallDepth, width, false) {
		return false
	}
	mapgenLinkRoom(parent, hall, mapgenReverseHallDirection(backEdge))
	return true
}

func mapgenExpandHall(parent *mapgenDecorByte, depth, hallDepth, width legacyInt32, avoid *mapgenDecorByte) legacyInt32 {
	kind := (*mapgenRoomGeometry)(unsafe.Pointer(parent)).kind
	theme := mapgenExpansionTheme()
	if hallDepth >= legacyInt32(memmap.Int32(0x5D4594, 1549816)) {
		return legacyInt32(bool2int(mapgenGrowRoomAtHall(theme, parent, kind, depth)))
	}
	expansion := mapgenChooseHallExpansion((*legacyUint32)(unsafe.Pointer(parent)))
	if expansion == 1 {
		return legacyInt32(bool2int(mapgenGrowRoomAtHall(theme, parent, kind, depth)))
	}

	anyTurn := false
	for _, turn := range [...]struct {
		left     bool
		active   legacyInt32
		required legacyInt32
		kinds    uintptr
	}{
		{true, 2 | 8 | 32 | 64, 2 | 8, 197812},
		{false, 4 | 16 | 32 | 64, 4 | 16, 197836},
	} {
		if expansion&turn.active == 0 {
			continue
		}
		turnKind := legacyInt32(memmap.Int32(0x587000, turn.kinds+4*uintptr(kind)))
		hall := (*mapgenDecorByte)(unsafe.Pointer(makeMapgenHall(theme, turnKind, width)))
		if hall == nil {
			return 0
		}
		back := mapgenHallTurnBack(legacyInt32(kind))
		if turn.left {
			back = mapgenReverseHallDirection(back)
		}
		position := mapgenPositionAlongSide(kind, parent, hall, turn.left)
		connected := mapgenExtendHall(theme, parent, hall, avoid, position, back, depth, hallDepth+1, width)
		if !connected && expansion&turn.required != 0 {
			return 0
		}
		anyTurn = anyTurn || connected
	}
	if !anyTurn {
		return 0
	}
	if expansion&(8|16|32) == 0 {
		return 1
	}
	hall := (*mapgenDecorByte)(unsafe.Pointer(makeMapgenHall(theme, legacyInt32(kind), width)))
	if hall == nil {
		return 0
	}
	position := mapgenPositionBeyond(kind, parent, hall)
	back := mapgenReverseHallDirection(mapgenHallDirection(legacyInt32(kind)))
	mapgenExtendHall(theme, parent, hall, avoid, position, back, depth, hallDepth+1, width)
	return 1
}
