package legacy

import (
	"math"
	"unsafe"
)

func selectMapgenRoomSurface(token legacyUint32) legacyUint32 {
	def := mapgenResolveDecorDefinition(token)
	if def == nil || def.wall_floor_count == 0 {
		return 0
	}
	index := rollMapgenRange(0, legacyInt32(def.wall_floor_count-1))
	ref := def.wall_floors_token
	for ; ref != 0 && index > 0; index-- {
		surface := mapgenResolveWallFloor(ref)
		if surface == nil {
			return 0
		}
		ref = surface.next_token
	}
	return ref
}

func mapgenHallFloorLength(origin *mapgenDecorFloat, length legacyInt32, start, end *mapgenRoomLinkRecord, fromLow bool) legacyInt32 {
	if start == nil || start.kind == 1 {
		length--
		if fromLow {
			*origin += mapgenCellSize
		}
	}
	if end == nil {
		return length
	}
	if end.kind == 1 {
		length--
		if !fromLow {
			*origin += mapgenCellSize
		}
	} else {
		length++
		if !fromLow {
			*origin -= mapgenCellSize
		}
	}
	return length
}

func mapgenRoomFloorInterior(room *mapgenRoomGeometry) (mapgenWaypointPoint, [2]legacyInt32) {
	links := (*mapgenRoomLinkRecord)(unsafe.Pointer(room))
	neighbor := func(direction int) *mapgenRoomLinkRecord {
		return mapgenResolveRoomLinkRecord(links.links[direction][0])
	}
	x := mapgenDecorFloat(math.Float32frombits(uint32(room.position[0])))
	y := mapgenDecorFloat(math.Float32frombits(uint32(room.position[1])))
	width := legacyInt32(room.cellDimensions[0])
	height := legacyInt32(room.cellDimensions[1])
	switch room.kind {
	case 1:
		x += mapgenCellSize
		y += mapgenCellSize
		width, height = width-2, height-2
	case 2:
		x += mapgenCellSize
		width -= 2
		height = mapgenHallFloorLength(&y, height, neighbor(0), neighbor(1), true)
	case 3:
		x += mapgenCellSize
		width -= 2
		height = mapgenHallFloorLength(&y, height, neighbor(1), neighbor(0), false)
	case 4:
		y += mapgenCellSize
		height -= 2
		width = mapgenHallFloorLength(&x, width, neighbor(2), neighbor(3), false)
	case 5:
		y += mapgenCellSize
		height -= 2
		width = mapgenHallFloorLength(&x, width, neighbor(3), neighbor(2), true)
	default:
		return mapgenWaypointPoint{}, [2]legacyInt32{}
	}
	return mapgenWaypointPoint{x: x, y: y}, [2]legacyInt32{width, height}
}

func generateMapgenRoomFloor(theme, raw *mapgenDecorByte, surface *mapgenWallFloor) legacyInt32 {
	if theme == nil || raw == nil || surface == nil {
		return 0
	}
	room := (*mapgenRoomGeometry)(unsafe.Pointer(raw))
	selectMapgenTileByName_51D4D0((*byte)(unsafe.Pointer(&surface.floor_name[0])))
	mapgenFillTileRectangle((*mapgenWorldPoint)(unsafe.Pointer(&room.position[0])),
		int32(room.cellDimensions[0]), int32(room.cellDimensions[1]), mapgenPlaceFillTile)

	origin, dimensions := mapgenRoomFloorInterior(room)
	for token := surface.fills_token; token != 0 && dimensions[0] > 0 && dimensions[1] > 0; {
		fill := mapgenResolveDecorFill(token)
		if fill == nil {
			break
		}
		area := mapgenFloorFillArea{
			origin: mapgenWorldPoint{x: float32(origin.x), y: float32(origin.y)},
			width:  int32(dimensions[0]),
			height: int32(dimensions[1]),
		}
		mapgenPlaceFloorFill(fill, area, uint32(fill._type))
		dimensions[0] -= 2
		dimensions[1] -= 2
		origin.x += mapgenCellSize
		origin.y += mapgenCellSize
		token = fill.next_token
	}
	return dimensions[0]
}

func generateMapgenRoom_524E00(theme, raw *mapgenDecorByte) {
	if theme == nil || raw == nil {
		return
	}
	ranked := (*mapgenRankedRoom)(unsafe.Pointer(raw))
	if ranked.flags&2 != 0 {
		return
	}
	surface := mapgenResolveWallFloor(selectMapgenRoomSurface(ranked.decor))
	if surface == nil {
		return
	}
	generateMapgenRoomFloor(theme, raw, surface)
	SelectMapgenWallDefinition_526CA0(mapgenDecorString(&surface.wall_name[0]))
	mapgenPlaceRoomBoundary((*mapgenRoomGeometry)(unsafe.Pointer(raw)))

	setMapgenWallMergeMode(0)
	mapgenVisitRoomNeighbors(ranked, false, func(neighbor *mapgenRankedRoom, direction legacyInt32) {
		mapgenReserveAdjacent(raw, (*mapgenDecorByte)(unsafe.Pointer(neighbor)), direction)
	})
	setMapgenWallMergeMode(1)
	generateMapgenRoomDoors_525510(theme, raw)
}
