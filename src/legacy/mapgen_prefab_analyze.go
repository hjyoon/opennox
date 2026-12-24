package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type mapgenPrefabAnalyzeDeps5262F0 struct {
	lookup func(*byte) int32
	load   func(int32) int32
	width  func(int32) float64
	height func(int32) float64

	firstObject func() *server.Object
	nextObject  func(*server.Object) *server.Object
	position    func(*server.Object, *mapgenWorldPoint) bool
	round       func(mapgenWorldPoint) mapgenPrefabIntPoint5262F0
	markerID    [mapgenPrefabDirections5262F0]func() uint32
}

func mapgenPrefabStoreMarker5262F0(direction int, point mapgenPrefabIntPoint5262F0, exit *mapgenPrefabExit5262F0) {
	if exit.present == 0 {
		exit.present = 1
		exit.mapgenPrefabIntPoint5262F0 = point
		exit.count = 1
		return
	}

	if direction == mapgenPrefabNorth5262F0 || direction == mapgenPrefabSouth5262F0 {
		if point.x < exit.x {
			exit.x = point.x
		}
		exit.y = point.y
	} else {
		if point.y < exit.y {
			exit.y = point.y
		}
		exit.x = point.x
	}
	exit.count++
}

// mapgenAnalyzePrefabWithDeps5262F0 preserves GAME.EXE 005262F0's write
// order and signed 32-bit comparisons. The original reads only the low word
// of each temporary object's PE32 extent before comparing it with the four
// 32-bit marker IDs; the native object field is deliberately narrowed here.
func mapgenAnalyzePrefabWithDeps5262F0(theme *mapgenThemeAlgorithm, prefab *mapgenThemePrefabRecord, deps mapgenPrefabAnalyzeDeps5262F0) bool {
	index := deps.lookup(&prefab.name[0])
	prefab.areaIndex = index
	if index == -1 {
		return false
	}

	deps.load(index)
	width := deps.width(prefab.areaIndex)
	heightIndex := prefab.areaIndex
	prefab.width = float32(width)
	prefab.height = float32(deps.height(heightIndex))

	// 00526345 passes the same position pair to 00503EC0 on every visit.
	// A failed lookup leaves the preceding coordinates in that pair.
	var position mapgenWorldPoint
	for object := deps.firstObject(); object != nil; object = deps.nextObject(object) {
		deps.position(object, &position)
		// 00526364 and 00526372 store each offset toward zero before the grid conversion.
		point := deps.round(mapgenWorldPoint{
			x: subX87Float32MemoryAndStore(position.x, 1),
			y: subX87Float32MemoryAndStore(position.y, 1),
		})
		extent := uint32(uint16(object.Extent))

		direction := -1
		if extent == deps.markerID[mapgenPrefabNorth5262F0]() {
			direction = mapgenPrefabNorth5262F0
		} else if extent == deps.markerID[mapgenPrefabSouth5262F0]() {
			direction = mapgenPrefabSouth5262F0
		} else if extent == deps.markerID[mapgenPrefabWest5262F0]() {
			direction = mapgenPrefabWest5262F0
		} else if extent == deps.markerID[mapgenPrefabEast5262F0]() {
			direction = mapgenPrefabEast5262F0
		}
		if direction >= 0 {
			mapgenPrefabStoreMarker5262F0(direction, point, &prefab.markers[direction])
		}
	}

	capacity := theme.midHallWidth + theme.hallWidthVariance
	groups := int32(0)
	for direction := range prefab.markers {
		exit := &prefab.markers[direction]
		if exit.present == 0 {
			continue
		}
		if exit.count > int32(prefab.maxMarkerCount) {
			prefab.maxMarkerCount = uint32(exit.count)
		}
		groups++
	}

	if int32(prefab.maxMarkerCount) > capacity || groups > 2 {
		return false
	}
	vertical := prefab.markers[mapgenPrefabNorth5262F0].present != 0 || prefab.markers[mapgenPrefabSouth5262F0].present != 0
	if !vertical {
		return true
	}
	horizontal := prefab.markers[mapgenPrefabEast5262F0].present != 0 || prefab.markers[mapgenPrefabWest5262F0].present != 0
	return !horizontal
}

func mapgenPrefabRuntimeDeps5262F0(world *server.Server) mapgenPrefabAnalyzeDeps5262F0 {
	return mapgenPrefabAnalyzeDeps5262F0{
		lookup: func(name *byte) int32 { return lookupMapgenArchiveRecordInWorld_5029A0(name, world) },
		load: func(index int32) int32 {
			return selectMapgenArchiveRecordInWorld_502D70(index, world)
		},
		width:  func(index int32) float64 { return mapgenArchiveWidthInWorld_502E70(index, world) },
		height: func(index int32) float64 { return mapgenArchiveHeightInWorld_502EA0(index, world) },
		firstObject: func() *server.Object {
			return firstMapgenStagedObjectInWorld(world)
		},
		nextObject: nextMapgenStagedObject,
		position: func(object *server.Object, position *mapgenWorldPoint) bool {
			return positionMapgenStagedObjectInWorld_503EC0(object, position, world)
		},
		round: func(point mapgenWorldPoint) mapgenPrefabIntPoint5262F0 {
			var grid [2]legacyUint32
			roundMapgenGridPoint_520DF0(&mapgenWaypointPoint{x: mapgenDecorFloat(point.x), y: mapgenDecorFloat(point.y)}, &grid)
			return mapgenPrefabIntPoint5262F0{x: int32(grid[0]), y: int32(grid[1])}
		},
		markerID: [mapgenPrefabDirections5262F0]func() uint32{
			func() uint32 { return mapArchive.northPrefab },
			func() uint32 { return memmap.Uint32(0x5D4594, mapgenPrefabSouthMarkerTypeOffset_833B00) },
			func() uint32 { return memmap.Uint32(0x5D4594, mapgenPrefabEastMarkerTypeOffset_833B04) },
			func() uint32 { return memmap.Uint32(0x5D4594, mapgenPrefabWestMarkerTypeOffset_833B08) },
		},
	}
}

var mapgenPrefabAnalyzeEntry5262F0 = func(theme *mapgenThemeAlgorithm, prefab *mapgenThemePrefabRecord, world *server.Server) bool {
	return mapgenAnalyzePrefabWithDeps5262F0(theme, prefab, mapgenPrefabRuntimeDeps5262F0(world))
}
