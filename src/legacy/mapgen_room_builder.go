package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
)

func mapgenGenerateBackdrop(theme *mapgenDecorByte) {
	half := mapgenThemeHalfGrid_4D452F()
	size := legacyInt32(2*half + 1)
	room := unsafe.Pointer(allocateMapgenRoom(int32(size), int32(size)))
	start := mapgenDecorFloat(float64(-half) * 32.526913)
	pos := mapgenWaypointPoint{x: start, y: start}
	setMapgenRoomPosBits((*legacyUint32)(room), &pos)
	for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
		other := (*mapgenRoomGeometry)(unsafe.Pointer(node))
		position := (*types.Pointf)(unsafe.Pointer(&other.position[0]))
		width := mapgenDecorFloat(math.Float32frombits(uint32(other.dimensions[0])))
		height := mapgenDecorFloat(math.Float32frombits(uint32(other.dimensions[1])))
		addMapgenOccupiedRect(room, position, float32(width), float32(height))
	}
	selectMapgenBackdrop(theme, (*mapgenDecorByte)(room))
	generateMapgenRoom(theme, (*mapgenDecorByte)(room))
	populateMapgenRoomDecor(theme, (*mapgenDecorByte)(room))
	freeMapgenRoom(room)
}

func mapgenBuildRooms(theme *mapgenDecorByte) legacyInt32 {
	makeMapgenStartingRoom(theme)
	if !placeMapgenInitialPrefabs(theme) {
		return 2
	}
	mapgenExpandStartingRooms()
	if !connectMapgenPrefabs(theme) {
		return 2
	}
	if !placeMapgenPrefabs(theme) {
		return 0
	}
	root := mapgenRankedRoomByToken(mapArchive.startingRoomToken_74EFD8)
	mapgenComputeRoomDistances(root, nil, 0)
	mapgenClassifyRooms(root)
	if memmap.Uint32(0x5D4594, 1549980) != 0 {
		mapgenGenerateBackdrop(theme)
	}
	if assignMapgenRoomDecor(theme) == 0 {
		return 2
	}
	for _, roomType := range [...]bool{true, false} {
		for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
			room := unsafe.Pointer(node)
			if mapgenIsHall(uint32((*mapgenRoomGeometry)(room).kind)) == roomType {
				setMapgenProgress(0x9c)
				generateMapgenRoom(theme, (*mapgenDecorByte)(room))
			}
		}
	}
	connectMapgenRoomLines(theme)
	placeMapgenAdjacentPortals()
	connectMapgenRoomPoints(theme)
	finishMapgenPopulation((*mapgenPopulateTheme)(unsafe.Pointer(theme)))
	return 1
}
