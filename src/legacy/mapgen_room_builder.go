package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"
)

type mapgenBackdropAccess struct {
	allocate   func(int32, int32) *mapgenRankedRoom
	position   func(*legacyUint32, *mapgenWaypointPoint)
	occupy     func(unsafe.Pointer, *types.Pointf, float32, float32) *mapGenOccupiedRect5227B0
	selectRoom func(*mapgenDecorByte, *mapgenDecorByte) legacyInt32
	generate   func(*mapgenDecorByte, *mapgenDecorByte)
	populate   func(*mapgenDecorByte, *mapgenDecorByte)
	release    func(unsafe.Pointer)
}

func mapgenGenerateBackdrop(theme *mapgenDecorByte) {
	mapgenBuildBackdrop(theme, mapgenBackdropAccess{
		allocate:   allocateMapgenRoom,
		position:   setMapgenRoomPosBits,
		occupy:     addMapgenOccupiedRect,
		selectRoom: selectMapgenBackdrop,
		generate:   generateMapgenRoom_524E00,
		populate:   populateMapgenRoomDecor,
		release:    freeMapgenRoom,
	})
}

func mapgenBuildBackdrop(theme *mapgenDecorByte, access mapgenBackdropAccess) {
	halfGrid := mapgenThemeHalfGrid_4D452F()
	side := 2*halfGrid + 1
	room := unsafe.Pointer(access.allocate(side, side))
	// GAME.EXE 004D4624 multiplies the negated cell count by the binary32
	// cell length and stores each axis with x87 truncation toward zero.
	origin := mapgenDecorFloat(storeFloat32TowardZero(mulFloat64TowardZero(float64(-halfGrid), mapgenCellSize)))
	position := mapgenWaypointPoint{x: origin, y: origin}
	access.position((*legacyUint32)(room), &position)
	for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
		other := (*mapgenRoomGeometry)(unsafe.Pointer(node))
		point := (*types.Pointf)(unsafe.Pointer(&other.position[0]))
		width := float32(mapgenRoomFloat(other.dimensions[0]))
		height := float32(mapgenRoomFloat(other.dimensions[1]))
		access.occupy(room, point, width, height)
	}
	raw := (*mapgenDecorByte)(room)
	access.selectRoom(theme, raw)
	access.generate(theme, raw)
	access.populate(theme, raw)
	access.release(room)
}

func mapgenBuildRooms(theme *mapgenThemeRecord) legacyInt32 {
	makeMapgenStartingRoom(&theme.mapgenThemeAlgorithm)
	legacyTheme := (*mapgenDecorByte)(unsafe.Pointer(theme))
	if !placeMapgenInitialPrefabs(&theme.mapgenPrefabTheme) {
		return 2
	}
	mapgenExpandStartingRooms()
	if !connectMapgenPrefabs(&theme.mapgenPrefabTheme) {
		return 2
	}
	if !placeMapgenPrefabs(theme) {
		return 0
	}
	rankMapgenStartingRooms_4D45D1()
	if theme.decorLists[mapgenDecorBackdropSlot].head != 0 {
		mapgenGenerateBackdrop(legacyTheme)
	}
	if assignMapgenRoomDecor(&theme.mapgenDecorTheme) == 0 {
		return 2
	}
	for _, roomType := range [...]bool{true, false} {
		for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
			room := unsafe.Pointer(node)
			if mapgenIsHall(uint32((*mapgenRoomGeometry)(room).kind)) == roomType {
				setMapgenProgress(0x9c)
				generateMapgenRoom_524E00(legacyTheme, (*mapgenDecorByte)(room))
			}
		}
	}
	connectMapgenRoomLines_522D30(&theme.mapgenThemeAlgorithm)
	placeMapgenAdjacentPortals()
	connectMapgenRoomPoints_522F40(&theme.mapgenThemeAlgorithm)
	finishMapgenPopulation(&theme.mapgenPopulateTheme)
	return 1
}

func rankMapgenStartingRooms_4D45D1() {
	mapgenComputeRoomDistances(mapgenRankedRoomByToken(mapArchive.startingRoomToken_74EFD8), nil, 0)
	// GAME.EXE 004D45E1 reloads the starting room after calculating distances.
	mapgenClassifyRooms(mapgenRankedRoomByToken(mapArchive.startingRoomToken_74EFD8))
}
