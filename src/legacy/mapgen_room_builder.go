package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

type mapgenBackdropAccess struct {
	allocate   func(int32, int32) *mapgenRoomRecord
	position   func(*mapgenRoomRecord, *mapgenWaypointPoint)
	occupy     func(*mapgenRoomRecord, *types.Pointf, float32, float32) *mapGenOccupiedRect5227B0
	selectRoom func(*mapgenThemeRecord, *mapgenRoomRecord) legacyInt32
	generate   func(*mapgenThemeRecord, *mapgenRoomRecord)
	populate   func(*mapgenThemeRecord, *mapgenRoomRecord)
	release    func(*mapgenRoomRecord)
}

func (layout *mapgenLayout) generateBackdrop(theme *mapgenThemeRecord, world *server.Server) {
	layout.buildBackdrop(theme, mapgenBackdropAccess{
		allocate: allocateMapgenRoom,
		position: func(room *mapgenRoomRecord, position *mapgenWaypointPoint) {
			setMapgenRoomPosition_521880(&room.mapgenRoomGeometry, position)
		},
		occupy:     addMapgenOccupiedRect,
		selectRoom: selectMapgenBackdrop,
		generate: func(theme *mapgenThemeRecord, room *mapgenRoomRecord) {
			generateMapgenRoom_524E00(theme, room, world)
		},
		populate: func(theme *mapgenThemeRecord, room *mapgenRoomRecord) {
			populateMapgenRoomDecor(theme, room, world)
		},
		release: freeMapgenRoomRecord_521A10,
	})
}

func (layout *mapgenLayout) buildBackdrop(theme *mapgenThemeRecord, access mapgenBackdropAccess) {
	halfGrid := mapgenHalfGrid(layout.algorithm().radius)
	side := 2*halfGrid + 1
	room := access.allocate(side, side)
	// GAME.EXE 004D4624 multiplies the negated cell count by the binary32
	// cell length and stores each axis with x87 truncation toward zero.
	origin := mapgenDecorFloat(storeFloat32TowardZero(mulFloat64TowardZero(float64(-halfGrid), mapgenCellSize)))
	position := mapgenWaypointPoint{x: origin, y: origin}
	access.position(room, &position)
	for node := layout.rooms.head; node != nil; node = mapgenNextListedRoom(node) {
		other := &node.mapgenRoomGeometry
		point := (*types.Pointf)(unsafe.Pointer(&other.position[0]))
		width := float32(mapgenRoomFloat(other.dimensions[0]))
		height := float32(mapgenRoomFloat(other.dimensions[1]))
		access.occupy(room, point, width, height)
	}
	access.selectRoom(theme, room)
	access.generate(theme, room)
	access.populate(theme, room)
	access.release(room)
}

func (layout *mapgenLayout) buildRooms(theme *mapgenThemeRecord, world *server.Server) legacyInt32 {
	layout.makeStartingRoom(&theme.mapgenThemeAlgorithm)
	if !layout.placeInitialPrefabs(&theme.mapgenPrefabTheme, world) {
		return 2
	}
	layout.expandStartingRooms_4D52F0()
	if !layout.connectPrefabs(&theme.mapgenPrefabTheme) {
		return 2
	}
	if !placeMapgenPrefabs(theme, world) {
		return 0
	}
	layout.rankStartingRooms_4D45D1()
	if theme.decorLists[mapgenDecorBackdropSlot].head != 0 {
		layout.generateBackdrop(theme, world)
	}
	if layout.assignRoomDecor(&theme.mapgenDecorTheme) == 0 {
		return 2
	}
	for _, roomType := range [...]bool{true, false} {
		for room := layout.rooms.head; room != nil; room = mapgenNextListedRoom(room) {
			if mapgenIsHall(uint32(room.kind)) == roomType {
				setMapgenProgress(0x9c)
				generateMapgenRoom_524E00(theme, room, world)
			}
		}
	}
	layout.connectRoomLines_522D30(&theme.mapgenThemeAlgorithm, world)
	layout.placeAdjacentPortals(world)
	layout.connectRoomPoints_522F40(&theme.mapgenThemeAlgorithm, world)
	layout.finishPopulation(theme, world)
	return 1
}

func (layout *mapgenLayout) rankStartingRooms_4D45D1() {
	mapgenComputeRoomDistances(mapgenRoomByToken(*layout.startingRoomWord()), nil, 0)
	// GAME.EXE 004D45E1 reloads the starting room after calculating distances.
	layout.classifyRooms(mapgenRoomByToken(*layout.startingRoomWord()))
}
