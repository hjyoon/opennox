package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	mapgenRingDirectionOffset_5B7524         = 0x5B7524 - 0x587000
	mapgenRingSideLength                     = 10
	mapgenRingBranchLength                   = 8
	mapgenRingOrigin_583BA0          float32 = 0x1.b71d02p+9
	mapgenRingCornerRise_583BA4      float32 = 4 * mapgenCellSize
	mapgenRingHallStep_583BA8        float32 = 0x1.4544e6p+7
)

func mapgenTrackExpansionRoom(room *mapgenDecorFloat) {
	record := (*mapgenRoomLinkRecord)(unsafe.Pointer(room))
	record.expansionNext = uint32(mapArchive.hallTrackingHead)
	mapArchive.hallTrackingHead = mapgenRegisterRoomLinkRecord(record)
}

func mapgenPlaceStartingRoom(room *mapgenDecorFloat, position *mapgenWaypointPoint) {
	raw := (*legacyUint32)(unsafe.Pointer(room))
	setMapgenRoomPosBits(raw, position)
	mapgenListRoom(raw)
}

func mapgenBuildHallRing() *mapgenDecorFloat {
	var rooms [4*mapgenRingSideLength + mapgenRingBranchLength]*mapgenDecorFloat
	var previous, branch *mapgenDecorFloat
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
				priorKind = (*mapgenRoomGeometry)(unsafe.Pointer(previous)).kind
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
				mapgenLinkRoom((*mapgenDecorByte)(unsafe.Pointer(hall)), (*mapgenDecorByte)(unsafe.Pointer(previous)), edge)
				mapgenLinkRoom((*mapgenDecorByte)(unsafe.Pointer(previous)), (*mapgenDecorByte)(unsafe.Pointer(hall)), edge^1)
			}
			position := mapgenWaypointPoint{
				x: mapgenDecorFloat(subX87Float32MemoryAndStore(cursorX, mapgenRingOrigin_583BA0)),
				y: mapgenDecorFloat(subX87Float32MemoryAndStore(cursorY, mapgenRingOrigin_583BA0)),
			}
			mapgenPlaceStartingRoom(hall, &position)
			previous = hall
		}
	}
	if branch == nil {
		return previous
	}
	last, first := (*mapgenDecorByte)(unsafe.Pointer(previous)), (*mapgenDecorByte)(unsafe.Pointer(rooms[0]))
	mapgenLinkRoom(last, first, 2)
	mapgenLinkRoom(first, last, 3)

	previous = branch
	geometry := (*mapgenRoomGeometry)(unsafe.Pointer(branch))
	cursorX = float32(mapgenRoomFloat(geometry.position[0]))
	height := float32(mapgenRoomFloat(geometry.dimensions[1]))
	branchY := float32(mapgenRoomFloat(geometry.position[1]))
	cursorY = addX87Float32MemoryAndStore(height, branchY)
	for range mapgenRingBranchLength {
		hall := allocateMapgenHall(3, 4, 5)
		if hall == nil {
			return nil
		}
		rooms[count] = hall
		count++
		mapgenLinkRoom((*mapgenDecorByte)(unsafe.Pointer(hall)), (*mapgenDecorByte)(unsafe.Pointer(previous)), 0)
		mapgenLinkRoom((*mapgenDecorByte)(unsafe.Pointer(previous)), (*mapgenDecorByte)(unsafe.Pointer(hall)), 1)
		position := mapgenWaypointPoint{x: mapgenDecorFloat(cursorX), y: mapgenDecorFloat(cursorY)}
		mapgenPlaceStartingRoom(hall, &position)
		previous = hall
		cursorY = addX87Float32MemoryAndStore(cursorY, mapgenRingHallStep_583BA8)
	}
	stride := legacyInt32(max(1, count/5))
	for i := rollMapgenRange(0, stride); i < legacyInt32(count); i += rollMapgenRange(1, stride) {
		mapgenTrackExpansionRoom(rooms[i])
	}
	mapArchive.startingRoomToken_74EFD8 = mapgenRegisterRoomLinkRecord((*mapgenRoomLinkRecord)(unsafe.Pointer(previous)))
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

type mapgenStartingRoomTheme struct {
	mode        legacyInt32
	_           [16]legacyInt32
	anchorCellY legacyInt32 // 0x44
}

var _ [0x44]byte = [unsafe.Offsetof(mapgenStartingRoomTheme{}.anchorCellY)]byte{}

func makeMapgenStartingRoom(theme *mapgenDecorByte) *mapgenDecorFloat {
	return buildMapgenStartingRoom(theme, prepareMapgenRoom)
}

func buildMapgenStartingRoom(raw *mapgenDecorByte, prepare func(*mapgenRoomThemeDimensions) *mapgenRankedRoom) *mapgenDecorFloat {
	mapArchive.hallTrackingHead = 0
	if raw == nil {
		return nil
	}
	theme := (*mapgenStartingRoomTheme)(unsafe.Pointer(raw))
	if theme.mode == 1 {
		return mapgenBuildHallRing()
	}
	room := prepare((*mapgenRoomThemeDimensions)(unsafe.Pointer(raw)))
	mapArchive.startingRoomToken_74EFD8 = mapgenRegisterRoomLinkRecord((*mapgenRoomLinkRecord)(unsafe.Pointer(room)))
	if room == nil {
		return nil
	}
	height := float32(mapgenRoomFloat(room.dimensions[1]))
	position := mapgenWaypointPoint{y: mapgenStartingRoomY(int32(theme.anchorCellY), height)}
	placed := (*mapgenDecorFloat)(unsafe.Pointer(room))
	mapgenPlaceStartingRoom(placed, &position)
	mapgenTrackExpansionRoom(placed)
	return placed
}

func mapgenExpandStartingRooms() {
	for room := mapgenResolveRoomLinkRecord(uint32(mapArchive.hallTrackingHead)); room != nil; room = mapgenResolveRoomLinkRecord(room.expansionNext) {
		raw := (*mapgenDecorByte)(unsafe.Pointer(room))
		size := (*mapgenRoomGeometry)(unsafe.Pointer(room)).cellDimensions
		switch room.kind {
		case 1:
			mapgenExpandRoom(raw, 0, 0, 0, nil)
		case 2, 3:
			mapgenExpandRoom(raw, 0, 0, legacyInt32(size[0]), nil)
		case 4, 5:
			mapgenExpandRoom(raw, 0, 0, legacyInt32(size[1]), nil)
		}
	}
}

func mapgenExpandRoom(room *mapgenDecorByte, depth, hallDepth, hallSize legacyInt32, avoid *mapgenDecorByte) legacyInt32 {
	depth++
	if depth >= legacyInt32(memmap.Int32(0x5D4594, 1549868)) {
		return 0
	}
	setMapgenProgress(0x9b)
	if (*mapgenRoomGeometry)(unsafe.Pointer(room)).kind == 1 {
		return mapgenExpandOrdinaryRoom(room, depth, hallDepth, hallSize, avoid)
	}
	return mapgenExpandHall(room, depth, hallDepth, hallSize, avoid)
}

func chooseMapgenHallExpansion_4D5D20(room *mapgenRoomGeometry) legacyInt32 {
	// 004D5D38 and 004D5D48 use signed comparisons before drawing.
	width, height := int32(room.cellDimensions[0]), int32(room.cellDimensions[1])
	if room.kind == 2 || room.kind == 3 {
		if width >= height {
			return 1
		}
	} else if height >= width {
		return 1
	}
	if rollMapgenRange(1, 100) <= legacyInt32(memmap.Int32(0x5D4594, 1549820)) {
		rollMapgenRange(1, 100)
		return 32
	}
	if rollMapgenRange(1, 100) <= legacyInt32(memmap.Int32(0x5D4594, 1549824)) {
		return 1
	}
	if rollMapgenRange(1, 100) >= 50 {
		return 4
	}
	return 2
}
