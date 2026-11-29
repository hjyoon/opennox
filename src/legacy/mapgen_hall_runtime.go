package legacy

import (
	"math"
	"unsafe"
)

const mapgenHallCellSize = 32.526913

func mapgenIsHall(kind uint32) bool {
	return kind >= 2 && kind <= 5
}

func mapgenHallDirection(kind legacyInt32) legacyInt32 {
	if mapgenIsHall(uint32(kind)) {
		return kind - 2
	}
	return 0
}

func mapgenHallTurnBack(kind legacyInt32) legacyInt32 {
	switch kind {
	case 2:
		return 3
	case 3:
		return 2
	case 5:
		return 1
	default:
		return 0
	}
}

func allocateMapgenHall(kind, width, depth legacyInt32) *mapgenDecorFloat {
	raw, _ := mapgenAllocateDecorRecord(mapgenRoomRecordSize)
	if raw == nil {
		return nil
	}
	room := (*mapgenRoomGeometry)(raw)
	room.kind = legacyUint32(kind)
	switch kind {
	case 2, 3:
		room.cellDimensions = [2]mapgenDimension{mapgenDimension(max(width, 1)), mapgenDimension(depth)}
	case 4, 5:
		room.cellDimensions = [2]mapgenDimension{mapgenDimension(depth), mapgenDimension(max(width, 1))}
	}
	for i, cells := range room.cellDimensions {
		world := float32(float64(cells) * mapgenHallCellSize)
		room.dimensions[i] = legacyUint32(math.Float32bits(world))
	}
	return (*mapgenDecorFloat)(raw)
}

func makeMapgenHall(raw *mapgenDecorByte, kind, size legacyInt32) *mapgenDecorFloat {
	if raw == nil {
		return nil
	}
	theme := (*[mapgenThemeWordCount]legacyInt32)(unsafe.Pointer(raw))
	depth := rollMapgenCentered(theme[1], theme[2])
	return allocateMapgenHall(kind, size, depth)
}

func setMapgenRoomPosBits(room *legacyUint32, pos *mapgenWaypointPoint) {
	setMapgenRoomPosition((*mapgenRoomGeometry)(unsafe.Pointer(room)), (*[2]float32)(unsafe.Pointer(pos)))
}

func mapgenListRoom(room *legacyUint32) {
	addMapgenListedRoom((*mapgenRoomListNode)(unsafe.Pointer(room)))
}

func mapgenUnlistRoom(room *mapgenDecorByte) {
	removeMapgenListedRoom((*mapgenRoomListNode)(unsafe.Pointer(room)))
}

func mapgenLinkRoom(room, neighbor *mapgenDecorByte, direction legacyInt32) {
	mapgenAddRoomLink((*mapgenRoomLinkRecord)(unsafe.Pointer(room)), (*mapgenRoomLinkRecord)(unsafe.Pointer(neighbor)), int(direction), mapgenRegisterRoomLinkRecord)
}

func mapgenLinkRoomBoth(room, neighbor *mapgenDecorByte, direction legacyInt32) {
	mapgenLinkRoomsBoth((*mapgenRoomLinkRecord)(unsafe.Pointer(room)), (*mapgenRoomLinkRecord)(unsafe.Pointer(neighbor)), int(direction), mapgenRegisterRoomLinkRecord, mapgenOppositeRoomDirection)
}

func mapgenHasTypeOneNeighbor(room *mapgenDecorByte, direction legacyInt32) legacyInt32 {
	return legacyInt32(bool2int(mapgenRoomHasTypeOneNeighbor((*mapgenRoomLinkRecord)(unsafe.Pointer(room)), int(direction), mapgenResolveRoomLinkRecord)))
}

func mapgenReverseHallDirection(direction legacyInt32) legacyInt32 {
	return legacyInt32(mapgenOppositeRoomDirection(int(direction)))
}

func prepareMapgenRoomWords(theme *mapgenDecorByte) *mapgenDecorFloat {
	return (*mapgenDecorFloat)(unsafe.Pointer(prepareMapgenRoom((*mapgenRoomThemeDimensions)(unsafe.Pointer(theme)))))
}

func rollMapgenRange(low, high legacyInt32) legacyInt32 {
	return legacyInt32(mapgenRandomRange(int32(low), int32(high)))
}

func rollMapgenCentered(center, spread legacyInt32) legacyInt32 {
	return legacyInt32(mapgenRandomCentered(int32(center), int32(spread)))
}

func mapgenThemeContainsRoom(theme, room *mapgenDecorByte) legacyInt32 {
	return legacyInt32(bool2int(mapgenRoomWithinTheme((*mapgenRoomGeometry)(unsafe.Pointer(room)), (*mapgenThemeBounds)(unsafe.Pointer(theme)).radius)))
}

func mapgenRoomFitsTheme(theme, room *mapgenDecorByte) legacyInt32 {
	return legacyInt32(bool2int(mapgenRoomFits((*mapgenRoomGeometry)(unsafe.Pointer(room)), (*mapgenThemeBounds)(unsafe.Pointer(theme)).radius, mapgenCurrentGrid().at)))
}

func findMapgenRoomAt(raw *mapgenDecorByte) unsafe.Pointer {
	return resolveMapgenPointer(uintptr(mapgenFindRoomOccupant((*mapgenRoomGeometry)(unsafe.Pointer(raw)), mapgenCurrentGrid().at)))
}

func freeMapgenRoom(raw unsafe.Pointer) {
	if raw != nil {
		mapgenReleaseListedRoom((*mapgenRoomListNode)(raw))
	}
}
