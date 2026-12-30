package legacy

import "github.com/opennox/opennox/v1/common/memmap"

const (
	mapgenRingDirectionOffset_5B7524         = 0x5B7524 - 0x587000
	mapgenRingSideLength                     = 10
	mapgenRingBranchLength                   = 8
	mapgenRingOrigin_583BA0          float32 = 0x1.b71d02p+9
	mapgenRingCornerRise_583BA4      float32 = 4 * mapgenCellSize
	mapgenRingHallStep_583BA8        float32 = 0x1.4544e6p+7
)

func (layout *mapgenLayout) trackExpansionRoom(room *mapgenRoomRecord) {
	room.expansionNext = *layout.expansionHeadWord()
	*layout.expansionHeadWord() = mapgenRoomToken(room)
}

func (layout *mapgenLayout) placeStartingRoom(room *mapgenRoomRecord, position *mapgenWaypointPoint) {
	setMapgenRoomPosition_521880(&room.mapgenRoomGeometry, position)
	layout.addRoom(room)
}

func (layout *mapgenLayout) buildHallRing() *mapgenRoomRecord {
	var rooms [4*mapgenRingSideLength + mapgenRingBranchLength]*mapgenRoomRecord
	var previous, branch *mapgenRoomRecord
	// GAME.EXE 004D4FCD stores each cursor movement and origin subtraction
	// separately as binary32 with x87 truncation toward zero.
	var cursorX, cursorY float32
	count := 0
	for side := range 4 {
		direction := legacyInt32(memmap.Int32(0x587000, uintptr(mapgenRingDirectionOffset_5B7524+4*side)))
		for i := range mapgenRingSideLength {
			hall := allocateMapgenHall(direction, 4, 5)
			if hall == nil {
				return nil
			}
			rooms[count] = hall
			count++

			var priorKind legacyUint32
			if previous != nil {
				priorKind = previous.kind
			}
			edge := legacyInt32(-1)
			switch direction {
			case 2:
				cursorY = subX87Float32MemoryAndStore(cursorY, mapgenRingHallStep_583BA8)
				edge = 1
			case 3:
				if priorKind == 4 {
					cursorX = addX87Float32MemoryAndStore(cursorX, mapgenCellSize)
					cursorY = addX87Float32MemoryAndStore(cursorY, mapgenRingCornerRise_583BA4)
				} else {
					cursorY = addX87Float32MemoryAndStore(cursorY, mapgenRingHallStep_583BA8)
				}
				edge = 0
			case 4:
				if previous != nil {
					cursorX = addX87Float32MemoryAndStore(cursorX, mapgenRingHallStep_583BA8)
					edge = 3
				}
			case 5:
				if priorKind == 3 {
					cursorY = addX87Float32MemoryAndStore(cursorY, mapgenCellSize)
				}
				cursorX = subX87Float32MemoryAndStore(cursorX, mapgenRingHallStep_583BA8)
				edge = 2
				if i == 5 {
					branch = hall
				}
			}
			if edge >= 0 {
				mapgenAddRoomLink(hall, previous, int(edge), mapgenRoomToken)
				mapgenAddRoomLink(previous, hall, int(edge^1), mapgenRoomToken)
			}
			position := mapgenWaypointPoint{
				x: mapgenDecorFloat(subX87Float32MemoryAndStore(cursorX, mapgenRingOrigin_583BA0)),
				y: mapgenDecorFloat(subX87Float32MemoryAndStore(cursorY, mapgenRingOrigin_583BA0)),
			}
			layout.placeStartingRoom(hall, &position)
			previous = hall
		}
	}
	if branch == nil {
		return previous
	}
	mapgenAddRoomLink(previous, rooms[0], 2, mapgenRoomToken)
	mapgenAddRoomLink(rooms[0], previous, 3, mapgenRoomToken)

	previous = branch
	cursorX = float32(mapgenRoomFloat(branch.position[0]))
	height := float32(mapgenRoomFloat(branch.dimensions[1]))
	branchY := float32(mapgenRoomFloat(branch.position[1]))
	cursorY = addX87Float32MemoryAndStore(height, branchY)
	for range mapgenRingBranchLength {
		hall := allocateMapgenHall(3, 4, 5)
		if hall == nil {
			return nil
		}
		rooms[count] = hall
		count++
		mapgenAddRoomLink(hall, previous, 0, mapgenRoomToken)
		mapgenAddRoomLink(previous, hall, 1, mapgenRoomToken)
		position := mapgenWaypointPoint{x: mapgenDecorFloat(cursorX), y: mapgenDecorFloat(cursorY)}
		layout.placeStartingRoom(hall, &position)
		previous = hall
		cursorY = addX87Float32MemoryAndStore(cursorY, mapgenRingHallStep_583BA8)
	}
	stride := legacyInt32(max(1, count/5))
	for i := rollMapgenRange(0, stride); i < legacyInt32(count); i += rollMapgenRange(1, stride) {
		layout.trackExpansionRoom(rooms[i])
	}
	*layout.startingRoomWord() = mapgenRoomToken(previous)
	return previous
}

func mapgenStartingRoomY(cell int32, height float32) mapgenDecorFloat {
	// GAME.EXE 004D4F74 loads the signed cell directly into x87 and
	// stores the position once, after subtracting the height and adding the margin.
	const margin_583BAC float32 = 0x1.8652acp+6
	anchor := mulFloat64TowardZero(float64(cell), mapgenCellSize)
	position := subX87Float32Memory(anchor, height)
	return mapgenDecorFloat(storeFloat32TowardZero(addX87Float32Memory(position, margin_583BAC)))
}

func (layout *mapgenLayout) makeStartingRoom(theme *mapgenThemeAlgorithm) *mapgenRoomRecord {
	return layout.buildStartingRoom(theme, prepareMapgenRoom)
}

func (layout *mapgenLayout) buildStartingRoom(theme *mapgenThemeAlgorithm, prepare func(*mapgenThemeAlgorithm) *mapgenRoomRecord) *mapgenRoomRecord {
	*layout.expansionHeadWord() = 0
	if theme == nil {
		return nil
	}
	if theme.skeleton == 1 {
		return layout.buildHallRing()
	}
	room := prepare(theme)
	*layout.startingRoomWord() = mapgenRoomToken(room)
	if room == nil {
		return nil
	}
	height := float32(mapgenRoomFloat(room.dimensions[1]))
	position := mapgenWaypointPoint{y: mapgenStartingRoomY(int32(theme.gridHalf), height)}
	layout.placeStartingRoom(room, &position)
	layout.trackExpansionRoom(room)
	return room
}

func (layout *mapgenLayout) expandStartingRooms_4D52F0() {
	for room := mapgenRoomByToken(*layout.expansionHeadWord()); room != nil; room = mapgenRoomByToken(room.expansionNext) {
		size := room.cellDimensions
		switch room.kind {
		case 1:
			layout.expandRoom_4D5350(room, 0, 0, 0, nil)
		case 2, 3:
			layout.expandRoom_4D5350(room, 0, 0, legacyInt32(size[0]), nil)
		case 4, 5:
			layout.expandRoom_4D5350(room, 0, 0, legacyInt32(size[1]), nil)
		}
	}
}

func (layout *mapgenLayout) expandRoom_4D5350(room *mapgenRoomRecord, depth, hallDepth, hallSize legacyInt32, avoid *mapgenRoomRecord) legacyInt32 {
	depth++
	if int32(depth) >= layout.algorithm().recursionLimit {
		return 0
	}
	setMapgenProgress(0x9b)
	if room.kind == 1 {
		return layout.expandOrdinaryRoom_4D53B0(room, depth, hallDepth, hallSize, avoid)
	}
	return layout.expandHall_4D5630(room, depth, hallDepth, hallSize, avoid)
}

func chooseMapgenHallExpansion_4D5D20(room *mapgenRoomGeometry, theme *mapgenThemeAlgorithm) legacyInt32 {
	// 004D5D38 and 004D5D48 use signed comparisons before drawing.
	width, height := int32(room.cellDimensions[0]), int32(room.cellDimensions[1])
	if room.kind == 2 || room.kind == 3 {
		if width >= height {
			return 1
		}
	} else if height >= width {
		return 1
	}
	branchDraw := mapgenRandomRange_526AC0(1, 100)
	if branchDraw <= theme.hallBranchRate {
		rollMapgenRange(1, 100)
		return 32
	}
	roomDraw := mapgenRandomRange_526AC0(1, 100)
	if roomDraw <= theme.hallRoomRate {
		return 1
	}
	if rollMapgenRange(1, 100) >= 50 {
		return 4
	}
	return 2
}
