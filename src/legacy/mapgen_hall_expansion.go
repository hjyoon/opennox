package legacy

import (
	"math"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	mapgenLeftTurnKindOffset_5B74B4  = 0x5B74B4 - 0x587000
	mapgenRightTurnKindOffset_5B74CC = 0x5B74CC - 0x587000
)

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

func (layout *mapgenLayout) finishHall(theme *mapgenThemeAlgorithm, hall, parent, avoid *mapgenRoomRecord, depth, hallDepth, width legacyInt32, fromRoom bool) bool {
	geometry := &hall.mapgenRoomGeometry
	existing := layout.findRoomAt_521200(geometry)
	if existing != nil {
		validKind := existing.kind == 1
		if fromRoom {
			validKind = !mapgenIsHall(uint32(existing.kind))
		}
		if !validKind || existing.flags&2 != 0 || existing == avoid ||
			mapgenRandomRange_526AC0(1, 100) > theme.mergeRate ||
			!mapgenAdjustHall(geometry, &existing.mapgenRoomGeometry) {
			freeMapgenRoomRecord_521A10(hall)
			return false
		}
		layout.addRoom(hall)
		direction := mapgenHallDirection_523920(legacyInt32(geometry.kind))
		mapgenLinkRoomBoth(hall, existing, direction)
		return true
	}

	layout.addRoom(hall)
	if fromRoom {
		avoid = parent
	}
	if layout.expandRoom_4D5350(hall, depth, hallDepth, width, avoid) != 0 {
		return true
	}
	layout.removeRoom(hall)
	freeMapgenRoomRecord_521A10(hall)
	return false
}

func (layout *mapgenLayout) expandOrdinaryRoom_4D53B0(room *mapgenRoomRecord, depth, hallDepth, hallWidth legacyInt32, avoid *mapgenRoomRecord) legacyInt32 {
	var available [4]bool
	anyDirection := false
	for dir := range available {
		available[dir] = !mapgenRoomHasTypeOneNeighbor(room, dir, mapgenRoomByToken)
		anyDirection = anyDirection || available[dir]
	}
	if !anyDirection {
		return 1
	}
	theme := layout.algorithm()
	direction := int(rollMapgenRange(0, 3))
	for attempts := 0; attempts < 8; {
		direction = (direction + 1) % len(available)
		if !available[direction] {
			continue
		}
		attempts++
		mean, spread := theme.midHallWidth, theme.hallWidthVariance
		width := rollMapgenRange(legacyInt32(mean-spread), legacyInt32(mean+spread))
		kind := legacyUint32(direction + 2)
		hall := makeMapgenHall(theme, legacyInt32(kind), width)
		if hall == nil {
			return 0
		}
		hallGeometry := &hall.mapgenRoomGeometry
		positioned := positionMapgenRoomAndHall_4D54A7(hallGeometry.kind, &room.mapgenRoomGeometry, hallGeometry, false, mapgenRandomRange_526AC0)
		setMapgenRoomPosition_521880(hallGeometry, &positioned)
		if !mapgenRoomWithinTheme(hallGeometry, theme.radius) {
			freeMapgenRoomRecord_521A10(hall)
			continue
		}
		back := mapgenReverseHallDirection(mapgenHallDirection_523920(legacyInt32(hallGeometry.kind)))
		mapgenAddRoomLink(hall, room, int(back), mapgenRoomToken)
		if layout.finishHall(theme, hall, room, avoid, depth, 1, width, true) {
			// 004D559D reads the hall kind again after the expansion succeeds.
			edge := mapgenHallDirection_523920(legacyInt32(hallGeometry.kind))
			mapgenAddRoomLink(room, hall, int(edge), mapgenRoomToken)
		}
	}
	return 1
}

func (layout *mapgenLayout) growRoomAtHall_4D5669(theme *mapgenThemeAlgorithm, hall *mapgenRoomRecord, depth legacyInt32) bool {
	for range 10 {
		room := prepareMapgenRoom(theme)
		if room == nil {
			return false
		}
		// 004D5682 reads the parent hall kind after each room allocation.
		point := positionMapgenRoomAndHall_4D54A7(hall.kind, &hall.mapgenRoomGeometry, &room.mapgenRoomGeometry, true, mapgenRandomRange_526AC0)
		setMapgenRoomPosition_521880(&room.mapgenRoomGeometry, &point)
		if !mapgenRoomFits(&room.mapgenRoomGeometry, theme.radius, layout.cellAt_520E60) {
			freeMapgenRoomRecord_521A10(room)
			continue
		}
		layout.addRoom(room)
		// 004D571E reads the kind again after publishing the room.
		direction := mapgenHallDirection_523920(legacyInt32(hall.kind))
		mapgenLinkRoomBoth(hall, room, direction)
		layout.expandRoom_4D5350(room, depth, 0, 0, room)
		return true
	}
	return false
}

func (layout *mapgenLayout) extendHall(theme *mapgenThemeAlgorithm, parent, hall, avoid *mapgenRoomRecord, backEdge, depth, hallDepth, width legacyInt32) bool {
	mapgenAddRoomLink(hall, parent, int(backEdge), mapgenRoomToken)
	if !mapgenRoomWithinTheme(&hall.mapgenRoomGeometry, theme.radius) {
		freeMapgenRoomRecord_521A10(hall)
		return false
	}
	if !layout.finishHall(theme, hall, parent, avoid, depth, hallDepth, width, false) {
		return false
	}
	mapgenAddRoomLink(parent, hall, int(mapgenReverseHallDirection(backEdge)), mapgenRoomToken)
	return true
}

func (layout *mapgenLayout) expandHall_4D5630(parent *mapgenRoomRecord, depth, hallDepth, width legacyInt32, avoid *mapgenRoomRecord) legacyInt32 {
	theme := layout.algorithm()
	if int32(hallDepth) >= theme.hallLimit {
		return legacyInt32(bool2int(layout.growRoomAtHall_4D5669(theme, parent, depth)))
	}
	geometry := &parent.mapgenRoomGeometry
	expansion := chooseMapgenHallExpansion_4D5D20(geometry, theme)
	if expansion == 1 {
		return legacyInt32(bool2int(layout.growRoomAtHall_4D5669(theme, parent, depth)))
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
		hall := makeMapgenHall(theme, turnKind, width)
		if hall == nil {
			return 0
		}
		// 004D578C and 004D596B read the parent kind after allocation.
		position := mapgenPositionAlongSide(geometry.kind, geometry, &hall.mapgenRoomGeometry, turn.left)
		setMapgenRoomPosition_521880(&hall.mapgenRoomGeometry, &position)
		// 004D57F6 and 004D59D2 read it again before linking the hall.
		var back legacyInt32
		if turn.left {
			back = mapgenHallOppositeReturnDirection_5239B0(legacyInt32(geometry.kind))
		} else {
			back = mapgenHallTurnBack_523970(legacyInt32(geometry.kind))
		}
		connected := layout.extendHall(theme, parent, hall, avoid, back, depth, hallDepth+1, width)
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
	hall := makeMapgenHall(theme, legacyInt32(geometry.kind), width)
	if hall == nil {
		return 0
	}
	position := mapgenPositionBeyond(geometry.kind, geometry, &hall.mapgenRoomGeometry)
	setMapgenRoomPosition_521880(&hall.mapgenRoomGeometry, &position)
	back := mapgenReverseHallDirection(mapgenHallDirection_523920(legacyInt32(geometry.kind)))
	layout.extendHall(theme, parent, hall, avoid, back, depth, hallDepth+1, width)
	return 1
}
