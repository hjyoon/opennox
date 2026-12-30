package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func selectMapgenRoomSurface_5244D0(token legacyUint32) legacyUint32 {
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

func mapgenHallFloorLength(origin *float32, length legacyInt32, start, end *mapgenRoomRecord, fromLow bool) legacyInt32 {
	if start == nil || start.kind == 1 {
		length--
		if fromLow {
			*origin = addX87Float32MemoryAndStore(*origin, mapgenCellSize)
		}
	}
	if end == nil {
		return length
	}
	if end.kind == 1 {
		length--
		if !fromLow {
			*origin = addX87Float32MemoryAndStore(*origin, mapgenCellSize)
		}
	} else {
		length++
		if !fromLow {
			*origin = addX87Float32MemoryAndStore(*origin, -mapgenCellSize)
		}
	}
	return length
}

// GAME.EXE 005246BD chooses the inset for the room type. Each shifted
// coordinate is stored as binary32 under the game startup x87 control word.
func mapgenRoomFloorInterior(room *mapgenRoomRecord) (mapgenWaypointPoint, [2]legacyInt32) {
	neighbor := func(direction int) *mapgenRoomRecord {
		return mapgenRoomByToken(room.links[direction][0])
	}
	x := math.Float32frombits(uint32(room.position[0]))
	y := math.Float32frombits(uint32(room.position[1]))
	width := legacyInt32(room.cellDimensions[0])
	height := legacyInt32(room.cellDimensions[1])
	switch room.kind {
	case 1:
		x = addX87Float32MemoryAndStore(x, mapgenCellSize)
		y = addX87Float32MemoryAndStore(y, mapgenCellSize)
		width, height = width-2, height-2
	case 2:
		x = addX87Float32MemoryAndStore(x, mapgenCellSize)
		width -= 2
		height = mapgenHallFloorLength(&y, height, neighbor(0), neighbor(1), true)
	case 3:
		x = addX87Float32MemoryAndStore(x, mapgenCellSize)
		width -= 2
		height = mapgenHallFloorLength(&y, height, neighbor(1), neighbor(0), false)
	case 4:
		y = addX87Float32MemoryAndStore(y, mapgenCellSize)
		height -= 2
		width = mapgenHallFloorLength(&x, width, neighbor(2), neighbor(3), false)
	case 5:
		y = addX87Float32MemoryAndStore(y, mapgenCellSize)
		height -= 2
		width = mapgenHallFloorLength(&x, width, neighbor(3), neighbor(2), true)
	default:
		return mapgenWaypointPoint{}, [2]legacyInt32{}
	}
	return mapgenWaypointPoint{x: mapgenDecorFloat(x), y: mapgenDecorFloat(y)}, [2]legacyInt32{width, height}
}

func generateMapgenRoomFloor_524680(theme *mapgenThemeRecord, room *mapgenRoomRecord, surface *mapgenWallFloor, world *server.Server) legacyInt32 {
	if theme == nil || room == nil || surface == nil {
		return 0
	}
	editor := mapgenRoomFloorEditor(world)
	editor.selectTileByName_51D4D0((*byte)(unsafe.Pointer(&surface.floor_name[0])))
	fillMapgenTileRectangle_5245A0((*mapgenWorldPoint)(unsafe.Pointer(&room.position[0])),
		int32(room.cellDimensions[0]), int32(room.cellDimensions[1]), editor.placeFillTile)

	origin, dimensions := mapgenRoomFloorInterior(room)
	area := mapgenFloorFillArea{
		origin: mapgenWorldPoint{x: float32(origin.x), y: float32(origin.y)},
		width:  int32(dimensions[0]),
		height: int32(dimensions[1]),
	}
	return placeMapgenRoomFloorLayers_52489E(surface.fills_token, area, func(fill *mapgenDecorFill, area mapgenFloorFillArea, kind uint32) int32 {
		return mapgenPlaceFloorFill(fill, area, kind, world)
	})
}

func placeMapgenRoomFloorLayers_52489E(token legacyUint32, area mapgenFloorFillArea,
	place func(*mapgenDecorFill, mapgenFloorFillArea, uint32) int32,
) legacyInt32 {
	for token != 0 && area.width > 0 && area.height > 0 {
		fill := mapgenResolveDecorFill(token)
		if fill == nil {
			break
		}
		place(fill, area, uint32(fill._type))
		area.width -= 2
		area.height -= 2
		area.origin.x = addX87Float32MemoryAndStore(area.origin.x, mapgenCellSize)
		area.origin.y = addX87Float32MemoryAndStore(area.origin.y, mapgenCellSize)
		token = fill.next_token
	}
	return legacyInt32(area.width)
}

func generateMapgenRoom_524E00(theme *mapgenThemeRecord, room *mapgenRoomRecord, world *server.Server) {
	if theme == nil || room == nil {
		return
	}
	if room.flags&2 != 0 {
		return
	}
	surface := mapgenResolveWallFloor(selectMapgenRoomSurface_5244D0(room.decor))
	if surface == nil {
		return
	}
	generateMapgenRoomFloor_524680(theme, room, surface, world)
	selectMapgenWallDefinitionInWorld_526CA0(mapgenDecorString(&surface.wall_name[0]), world)
	mapgenPlaceRoomBoundary(&room.mapgenRoomGeometry, world)

	setMapgenWallMergeMode_526C80(0, world)
	mapgenVisitRoomNeighbors(room, false, func(neighbor *mapgenRoomRecord, direction legacyInt32) {
		mapgenReserveAdjacent(room, neighbor, direction, world)
	})
	setMapgenWallMergeMode_526C80(1, world)
	generateMapgenRoomDoors_525510(theme, room, world)
}
