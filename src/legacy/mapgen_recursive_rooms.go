package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"math"
	"runtime"
	"unsafe"
)

const mapgenThemeOffset = 1549796

const (
	mapgenRingDirectionOffset                  = 197924
	mapgenRingSideLength                       = 10
	mapgenRingBranchLength                     = 8
	mapgenRingHallStep        mapgenDecorFloat = 162.63457
	mapgenRingOrigin          mapgenDecorFloat = 878.22662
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
	var cursor mapgenWaypointPoint
	count := 0
	for side := range 4 {
		direction := legacyInt32(memmap.Int32(0x587000, uintptr(mapgenRingDirectionOffset+4*side)))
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
				cursor.field_4 -= mapgenRingHallStep
				edge = 1
			case 3:
				if priorKind == 4 {
					cursor.field_0 += mapgenDecorFloat(mapgenCellSize)
					cursor.field_4 += 130.10765
				} else {
					cursor.field_4 += mapgenRingHallStep
				}
				edge = 0
			case 4:
				if previous != nil {
					cursor.field_0 += mapgenRingHallStep
					edge = 3
				}
			case 5:
				if priorKind == 3 {
					cursor.field_4 += mapgenDecorFloat(mapgenCellSize)
				}
				cursor.field_0 -= mapgenRingHallStep
				edge = 2
				if i == 5 {
					branch = hall
				}
			}
			if edge >= 0 {
				mapgenLinkRoom((*mapgenDecorByte)(unsafe.Pointer(hall)), (*mapgenDecorByte)(unsafe.Pointer(previous)), edge)
				mapgenLinkRoom((*mapgenDecorByte)(unsafe.Pointer(previous)), (*mapgenDecorByte)(unsafe.Pointer(hall)), edge^1)
			}
			position := mapgenWaypointPoint{field_0: cursor.field_0 - mapgenRingOrigin, field_4: cursor.field_4 - mapgenRingOrigin}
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
	cursor.field_0 = mapgenDecorFloat(math.Float32frombits(uint32(geometry.position[0])))
	cursor.field_4 = mapgenDecorFloat(math.Float32frombits(uint32(geometry.position[1])) +
		math.Float32frombits(uint32(geometry.dimensions[1])))
	for range mapgenRingBranchLength {
		hall := allocateMapgenHall(3, 4, 5)
		if hall == nil {
			return nil
		}
		rooms[count] = hall
		count++
		mapgenLinkRoom((*mapgenDecorByte)(unsafe.Pointer(hall)), (*mapgenDecorByte)(unsafe.Pointer(previous)), 0)
		mapgenLinkRoom((*mapgenDecorByte)(unsafe.Pointer(previous)), (*mapgenDecorByte)(unsafe.Pointer(hall)), 1)
		mapgenPlaceStartingRoom(hall, &cursor)
		previous = hall
		cursor.field_4 += mapgenRingHallStep
	}
	stride := legacyInt32(max(1, count/5))
	for i := rollMapgenRange(0, stride); i < legacyInt32(count); i += rollMapgenRange(1, stride) {
		mapgenTrackExpansionRoom(rooms[i])
	}
	mapArchive.roomHead = mapgenRegisterRoomLinkRecord((*mapgenRoomLinkRecord)(unsafe.Pointer(previous)))
	return previous
}

func mapgenStartingRoomY(cell int32, height float32) mapgenDecorFloat {
	const margin = float32(97.580734)
	width := float32(cell)
	if mapgenFloatEvalMethod > 0 {
		return mapgenDecorFloat(float64(width)*mapgenCellSize - float64(height) + float64(margin))
	}
	scaled := float32(width * mapgenCellSize)
	relative := scaled - height
	// The ARM64 C compiler contracts the product and subtraction.
	if runtime.GOARCH == "arm64" {
		relative = float32(math.FMA(float64(width), mapgenCellSize, -float64(height)))
	}
	return mapgenDecorFloat(relative + margin)
}

func makeMapgenStartingRoom(theme *mapgenDecorByte) *mapgenDecorFloat {
	mapArchive.hallTrackingHead = 0
	if theme == nil {
		return nil
	}
	words := (*[mapgenThemeWordCount]legacyInt32)(unsafe.Pointer(theme))
	if words[0] == 1 {
		return mapgenBuildHallRing()
	}
	room := prepareMapgenRoomWords(theme)
	if room == nil {
		return nil
	}
	mapArchive.roomHead = mapgenRegisterRoomLinkRecord((*mapgenRoomLinkRecord)(unsafe.Pointer(room)))
	size := (*mapgenRoomGeometry)(unsafe.Pointer(room)).dimensions[1]
	position := mapgenWaypointPoint{field_4: mapgenStartingRoomY(int32(words[17]), math.Float32frombits(uint32(size)))}
	mapgenPlaceStartingRoom(room, &position)
	mapgenTrackExpansionRoom(room)
	return room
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

func mapgenChooseHallExpansion(raw *legacyUint32) legacyInt32 {
	room := (*mapgenRoomGeometry)(unsafe.Pointer(raw))
	width, height := uint32(room.cellDimensions[0]), uint32(room.cellDimensions[1])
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
