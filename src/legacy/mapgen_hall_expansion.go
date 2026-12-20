package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	mapgenLeftTurnKindOffset_5B74B4  = 0x5B74B4 - 0x587000
	mapgenRightTurnKindOffset_5B74CC = 0x5B74CC - 0x587000
)

func mapgenExpansionTheme() *mapgenDecorByte {
	return (*mapgenDecorByte)(memmap.PtrOff(0x5D4594, mapgenThemeOffset_74EB78))
}

func mapgenPositionBeyond(kind legacyUint32, parent, child *mapgenRoomGeometry) mapgenWaypointPoint {
	x := math.Float32frombits(uint32(parent.position[0]))
	y := math.Float32frombits(uint32(parent.position[1]))
	switch kind {
	case 2:
		y = subX87Float32MemoryAndStore(y, math.Float32frombits(uint32(child.dimensions[1])))
	case 3:
		y = addX87Float32MemoryAndStore(math.Float32frombits(uint32(parent.dimensions[1])), y)
	case 4:
		x = addX87Float32MemoryAndStore(math.Float32frombits(uint32(parent.dimensions[0])), x)
	case 5:
		x = subX87Float32MemoryAndStore(x, math.Float32frombits(uint32(child.dimensions[0])))
	}
	return mapgenWaypointPoint{x: mapgenDecorFloat(x), y: mapgenDecorFloat(y)}
}

func positionMapgenRoomAndHall_4D54A7(kind legacyUint32, parent, child *mapgenRoomGeometry, attachingRoom bool,
	roll func(int32, int32) int32,
) mapgenWaypointPoint {
	room, other := parent, child
	if attachingRoom {
		room, other = child, parent
	}
	// The branches at 004D54A7 and 004D5693 store X before computing Y.
	if kind == 2 || kind == 3 {
		x := mapgenRoomOffset(room, other, 0, attachingRoom, roll)
		y := mapgenPositionBeyond(kind, parent, child).y
		return mapgenWaypointPoint{x: x, y: y}
	}
	x := mapgenPositionBeyond(kind, parent, child).x
	y := mapgenRoomOffset(room, other, 1, attachingRoom, roll)
	return mapgenWaypointPoint{x: x, y: y}
}

func mapgenAlignEnd(origin, size, childSize float32) float32 {
	// The turn branches keep the far edge in x87 across FADD and FSUB.
	edge := addX87Float32Memory(loadX87Float32(size), origin)
	return storeFloat32TowardZero(subX87Float32Memory(edge, childSize))
}

func mapgenPositionAlongSide(kind legacyUint32, parent, hall *mapgenRoomGeometry, left bool) mapgenWaypointPoint {
	x := math.Float32frombits(uint32(parent.position[0]))
	y := math.Float32frombits(uint32(parent.position[1]))
	parentWidth := math.Float32frombits(uint32(parent.dimensions[0]))
	parentHeight := math.Float32frombits(uint32(parent.dimensions[1]))
	hallWidth := math.Float32frombits(uint32(hall.dimensions[0]))
	hallHeight := math.Float32frombits(uint32(hall.dimensions[1]))
	switch kind {
	case 2:
		if left {
			x = subX87Float32MemoryAndStore(x, hallWidth)
		} else {
			x = addX87Float32MemoryAndStore(parentWidth, x)
		}
	case 3:
		if left {
			x = addX87Float32MemoryAndStore(parentWidth, x)
		} else {
			x = subX87Float32MemoryAndStore(x, hallWidth)
		}
		y = mapgenAlignEnd(y, parentHeight, hallHeight)
	case 4:
		x = mapgenAlignEnd(x, parentWidth, hallWidth)
		if left {
			y = subX87Float32MemoryAndStore(y, hallHeight)
		} else {
			y = addX87Float32MemoryAndStore(parentHeight, y)
		}
	case 5:
		if left {
			y = addX87Float32MemoryAndStore(parentHeight, y)
		} else {
			y = subX87Float32MemoryAndStore(y, hallHeight)
		}
	}
	return mapgenWaypointPoint{x: mapgenDecorFloat(x), y: mapgenDecorFloat(y)}
}

func mapgenFinishHall(hall, parent, avoid *mapgenDecorByte, depth, hallDepth, width legacyInt32, fromRoom bool) bool {
	raw := unsafe.Pointer(hall)
	geometry := (*mapgenRoomGeometry)(raw)
	existing := findMapgenRoomAt_521200(geometry)
	if existing != nil {
		validKind := existing.kind == 1
		if fromRoom {
			validKind = !mapgenIsHall(uint32(existing.kind))
		}
		if !validKind || existing.flags&2 != 0 || unsafe.Pointer(existing) == unsafe.Pointer(avoid) ||
			rollMapgenRange(1, 100) > legacyInt32(memmap.Int32(0x5D4594, mapgenThemeOffset_74EB78+4*mapgenThemeMergeRateIndex)) ||
			!mapgenAdjustHall(geometry, &existing.mapgenRoomGeometry) {
			freeMapgenRoom(raw)
			return false
		}
		mapgenListRoom((*legacyUint32)(raw))
		direction := mapgenHallDirection(legacyInt32(geometry.kind))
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
	geometry := (*mapgenRoomGeometry)(unsafe.Pointer(room))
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
		hallGeometry := (*mapgenRoomGeometry)(unsafe.Pointer(hall))
		positioned := positionMapgenRoomAndHall_4D54A7(hallGeometry.kind, geometry, hallGeometry, false, mapgenRandomRange)
		setMapgenRoomPosBits((*legacyUint32)(unsafe.Pointer(hall)), &positioned)
		if mapgenThemeContainsRoom(theme, hall) == 0 {
			freeMapgenRoom(unsafe.Pointer(hall))
			continue
		}
		back := mapgenReverseHallDirection(mapgenHallDirection(legacyInt32(hallGeometry.kind)))
		mapgenLinkRoom(hall, room, back)
		if mapgenFinishHall(hall, room, avoid, depth, 1, width, true) {
			// 004D559D reads the hall kind again after the expansion succeeds.
			edge := mapgenHallDirection(legacyInt32(hallGeometry.kind))
			mapgenLinkRoom(room, hall, edge)
		}
	}
	return 1
}

func growMapgenRoomAtHall_4D5669(theme, hall *mapgenDecorByte, depth legacyInt32) bool {
	geometry := (*mapgenRoomGeometry)(unsafe.Pointer(hall))
	for range 10 {
		room := (*mapgenDecorByte)(unsafe.Pointer(prepareMapgenRoomWords(theme)))
		if room == nil {
			return false
		}
		raw := unsafe.Pointer(room)
		// 004D5682 reads the parent hall kind after each room allocation.
		point := positionMapgenRoomAndHall_4D54A7(geometry.kind, geometry, (*mapgenRoomGeometry)(raw), true, mapgenRandomRange)
		setMapgenRoomPosBits((*legacyUint32)(raw), &point)
		if mapgenRoomFitsTheme(theme, room) == 0 {
			freeMapgenRoom(raw)
			continue
		}
		mapgenListRoom((*legacyUint32)(raw))
		// 004D571E reads the kind again after publishing the room.
		mapgenLinkRoomBoth(hall, room, mapgenHallDirection(legacyInt32(geometry.kind)))
		mapgenExpandRoom(room, depth, 0, 0, room)
		return true
	}
	return false
}

func mapgenExtendHall(theme, parent, hall, avoid *mapgenDecorByte, backEdge, depth, hallDepth, width legacyInt32) bool {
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
	geometry := (*mapgenRoomGeometry)(unsafe.Pointer(parent))
	theme := mapgenExpansionTheme()
	if hallDepth >= legacyInt32(memmap.Int32(0x5D4594, 1549816)) {
		return legacyInt32(bool2int(growMapgenRoomAtHall_4D5669(theme, parent, depth)))
	}
	expansion := chooseMapgenHallExpansion_4D5D20(geometry)
	if expansion == 1 {
		return legacyInt32(bool2int(growMapgenRoomAtHall_4D5669(theme, parent, depth)))
	}

	anyTurn := false
	for _, turn := range [...]struct {
		left            bool
		active          legacyInt32
		required        legacyInt32
		kindTableOffset uintptr
	}{
		{true, 2 | 8 | 32 | 64, 2 | 8, mapgenLeftTurnKindOffset_5B74B4},
		{false, 4 | 16 | 32 | 64, 4 | 16, mapgenRightTurnKindOffset_5B74CC},
	} {
		if expansion&turn.active == 0 {
			continue
		}
		turnKind := legacyInt32(memmap.Int32(0x587000, turn.kindTableOffset+4*uintptr(geometry.kind)))
		hall := (*mapgenDecorByte)(unsafe.Pointer(makeMapgenHall(theme, turnKind, width)))
		if hall == nil {
			return 0
		}
		// 004D578C and 004D596B read the parent kind after allocation.
		rawHall := unsafe.Pointer(hall)
		position := mapgenPositionAlongSide(geometry.kind, geometry, (*mapgenRoomGeometry)(rawHall), turn.left)
		setMapgenRoomPosBits((*legacyUint32)(rawHall), &position)
		// 004D57F6 and 004D59D2 read it again before linking the hall.
		back := mapgenHallTurnBack(legacyInt32(geometry.kind))
		if turn.left {
			back = mapgenReverseHallDirection(back)
		}
		connected := mapgenExtendHall(theme, parent, hall, avoid, back, depth, hallDepth+1, width)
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
	hall := (*mapgenDecorByte)(unsafe.Pointer(makeMapgenHall(theme, legacyInt32(geometry.kind), width)))
	if hall == nil {
		return 0
	}
	rawHall := unsafe.Pointer(hall)
	position := mapgenPositionBeyond(geometry.kind, geometry, (*mapgenRoomGeometry)(rawHall))
	setMapgenRoomPosBits((*legacyUint32)(rawHall), &position)
	back := mapgenReverseHallDirection(mapgenHallDirection(legacyInt32(geometry.kind)))
	mapgenExtendHall(theme, parent, hall, avoid, back, depth, hallDepth+1, width)
	return 1
}
