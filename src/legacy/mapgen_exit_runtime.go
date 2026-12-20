package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mapgenExitRoom struct {
	mapgenRoomGeometry
	_       [216 - unsafe.Sizeof(mapgenRoomGeometry{})]byte
	blocked [4]byte
}

var _ [216]byte = [unsafe.Offsetof(mapgenExitRoom{}.blocked)]byte{}

type mapgenExitPlacementAccess struct {
	selectType func(*byte)
	spawn      func(*mapgenWorldPoint) *server.Object
	round      func(*mapgenWorldPoint) (int32, int32)
	occupy     func(*mapgenExitRoom, *mapgenWorldPoint, float32, float32)
}

func mapgenExitCenter_522B02(dimension, edge float32) float32 {
	half := mulX87Float32Memory(loadX87Float32(dimension), 0.5)
	center := addX87Float32Memory(half, edge)
	return storeFloat32TowardZero(addX87Float32Memory(center, 1))
}

func mapgenPlaceExit(room *mapgenExitRoom, definition *mapgenExitDefinition, access mapgenExitPlacementAccess) *server.Object {
	if room == nil || definition == nil {
		return nil
	}
	side := definition.side
	if side >= uint32(len(room.blocked)) || room.blocked[side] != 0 {
		return nil
	}
	left := math.Float32frombits(uint32(room.bounds[0]))
	top := math.Float32frombits(uint32(room.bounds[1]))
	right := math.Float32frombits(uint32(room.bounds[2]))
	bottom := math.Float32frombits(uint32(room.bounds[3]))
	width := math.Float32frombits(uint32(room.dimensions[0]))
	height := math.Float32frombits(uint32(room.dimensions[1]))
	var position mapgenWorldPoint
	switch side {
	case 0:
		position.x = mapgenExitCenter_522B02(width, left)
		position.y = addX87Float32MemoryAndStore(top, 10)
	case 1:
		position.x = mapgenExitCenter_522B02(width, left)
		position.y = subX87Float32MemoryAndStore(bottom, 10)
	case 2:
		position.x = subX87Float32MemoryAndStore(right, 10)
		position.y = mapgenExitCenter_522B02(height, top)
	case 3:
		position.x = addX87Float32MemoryAndStore(left, 10)
		position.y = mapgenExitCenter_522B02(height, top)
	}
	access.selectType(&definition.name[0])
	object := access.spawn(&position)
	if object == nil {
		return nil
	}

	col, row := access.round(&position)
	var columns, rows int32
	switch definition.side {
	case 0:
		col--
		columns, rows = 3, 2
	case 1:
		col--
		row -= 2
		columns, rows = 3, 2
	case 2:
		col -= 2
		row--
		columns, rows = 2, 3
	case 3:
		row--
		columns, rows = 2, 3
	}
	origin := mapgenWorldPoint{x: mapgenExitCellToWorld(col), y: mapgenExitCellToWorld(row)}
	access.occupy(room, &origin, mapgenExitCellToWorld(columns), mapgenExitCellToWorld(rows))
	return object
}

func mapgenExitCellToWorld(cells int32) float32 {
	return storeFloat32TowardZero(mulFloat64TowardZero(float64(cells), mapgenCellSize))
}

func mapgenSetExitDestination(object *server.Object, destination *byte, usesExitXfer func(*server.Object) bool) bool {
	if object == nil || destination == nil || !usesExitXfer(object) {
		return false
	}
	// 00527D8E reads collision data after the transfer type lookup.
	collision := (*server.ExitCollideData)(object.CollideData)
	if collision == nil {
		return false
	}
	name := &collision.MapName
	for index := range name {
		value := *(*byte)(unsafe.Add(unsafe.Pointer(destination), index))
		if value == 0 {
			clear(name[index:])
			break
		}
		name[index] = value
	}
	return true
}

type mapgenMakeExitAccess struct {
	farthest       func() *mapgenExitRoom
	previous       func(*mapgenExitRoom) *mapgenExitRoom
	place          func(*mapgenExitRoom, *mapgenExitDefinition) *server.Object
	setDestination func(*server.Object, *byte) bool
}

func mapgenMakeExit(theme *mapgenExitTheme, access mapgenMakeExitAccess) bool {
	if theme == nil || theme.exitCount == 0 {
		return true
	}
	for room := access.farthest(); room != nil; room = access.previous(room) {
		if room.kind != 1 {
			continue
		}
		for index := int32(0); index < theme.exitCount && index < int32(len(theme.exits)); index++ {
			object := access.place(room, &theme.exits[index])
			if object != nil {
				access.setDestination(object, &theme.destination[0])
				return true
			}
		}
	}
	return false
}

func mapgenPlaceExitProduction(room *mapgenExitRoom, definition *mapgenExitDefinition) *server.Object {
	return mapgenPlaceExit(room, definition, mapgenExitPlacementAccess{
		selectType: func(name *byte) {
			selectMapgenObjectType(alloc.GoString(name))
		},
		spawn: spawnMapgenObject,
		round: func(position *mapgenWorldPoint) (int32, int32) {
			return int32(mapgenGridCoordinate(position.x)), int32(mapgenGridCoordinate(position.y))
		},
		occupy: func(room *mapgenExitRoom, position *mapgenWorldPoint, width, height float32) {
			addMapgenOccupiedRect(unsafe.Pointer(room), (*types.Pointf)(unsafe.Pointer(position)), width, height)
		},
	})
}

func mapgenSetExitDestinationProduction(object *server.Object, destination *byte) bool {
	return mapgenSetExitDestination(object, destination, func(object *server.Object) bool {
		return mapgenObjectTypeXfer(object) == Get_nox_xxx_XFerExit_4F4B90()
	})
}

func makeMapgenExit(theme *mapgenExitTheme) bool {
	return mapgenMakeExit(theme, mapgenMakeExitAccess{
		farthest: func() *mapgenExitRoom {
			return (*mapgenExitRoom)(unsafe.Pointer(mapgenRoomRanking.farthest))
		},
		previous: func(room *mapgenExitRoom) *mapgenExitRoom {
			return (*mapgenExitRoom)(unsafe.Pointer(mapgenPreviousSortedRoom((*mapgenRankedRoom)(unsafe.Pointer(room)))))
		},
		place:          mapgenPlaceExitProduction,
		setDestination: mapgenSetExitDestinationProduction,
	})
}
