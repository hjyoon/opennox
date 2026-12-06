package legacy

import (
	"unsafe"

	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mapgenPlacePoint503B30 struct {
	x float32
	y float32
}

type mapgenPlaceGeometry503B30 struct {
	bounds   [4]int32
	delta    [2]int32
	wallSize [2]uint32
	wallSpan [2]float32
}

type mapgenPlaceDeps503B30 struct {
	fixCoords              func(mapgenPlacePoint503B30) (mapgenPlacePoint503B30, bool)
	placementReady         func() bool
	loadSelected           func() bool
	geometry               func(mapgenPlacePoint503B30, mapgenPlacePoint503B30) (mapgenPlaceGeometry503B30, bool)
	storeGeometry          func(mapgenPlaceGeometry503B30)
	placeTiles             func([2]int32) bool
	placeWalls             func([2]int32) bool
	placeWaypoints         func([2]int32) bool
	placeObjects           func([2]int32) bool
	prepareWaypoints       func()
	markPendingWaypoints   func()
	fixupPendingObjects    func([4]int32)
	placeGroups            func([2]int32) bool
	clearWaypointTempIDs   func()
	clearObjectScriptIDs   func()
	finalizeWaypoints      func()
	finalizePendingObjects func()
	markPlaced             func()
	hasScriptPayload       func() bool
	finishScriptPayload    func([2]int32)
	advancePlacementIndex  func()
}

// mapgenPlaceWithDeps503B30 preserves GAME.EXE 00503B30's partial-commit
// order. A failed placement deliberately leaves every successful earlier
// stage applied, just as the original nested call chain did.
func mapgenPlaceWithDeps503B30(at mapgenPlacePoint503B30, deps mapgenPlaceDeps503B30) bool {
	fixed, ok := deps.fixCoords(at)
	if !ok {
		return false
	}
	if !deps.placementReady() && !deps.loadSelected() {
		return false
	}
	geometry, ok := deps.geometry(at, fixed)
	if !ok {
		return false
	}
	deps.storeGeometry(geometry)
	if !deps.placeTiles(geometry.delta) {
		return false
	}
	if !deps.placeWalls(geometry.delta) {
		return false
	}
	if !deps.placeWaypoints(geometry.delta) {
		return false
	}
	if !deps.placeObjects(geometry.delta) {
		return false
	}

	deps.prepareWaypoints()
	deps.markPendingWaypoints()
	deps.fixupPendingObjects(geometry.bounds)
	if !deps.placeGroups(geometry.delta) {
		return false
	}
	deps.clearWaypointTempIDs()
	deps.clearObjectScriptIDs()
	deps.finalizeWaypoints()
	deps.finalizePendingObjects()
	deps.markPlaced()
	if deps.hasScriptPayload() {
		deps.finishScriptPayload(geometry.delta)
	}
	deps.advancePlacementIndex()
	return true
}

func mapgenPlaceRuntimeGeometry503B30(
	at mapgenPlacePoint503B30,
	fixed mapgenPlacePoint503B30,
) (mapgenPlaceGeometry503B30, bool) {
	selected := mapArchive.selectedArchiveIndex
	records := mapArchive.archiveRecords
	if records == nil || selected >= mapArchive.archiveRecordCount {
		return mapgenPlaceGeometry503B30{}, false
	}
	record := unsafe.Add(records, uintptr(selected)*game4MapRecordBytes)
	var bounds [4]int32
	var corners [8]int32
	buildMapgenPlaceBounds(&mapgenWorldPoint{x: at.x, y: at.y}, &mapgenWorldPoint{x: fixed.x, y: fixed.y}, record, &corners, &bounds)
	delta := [2]int32{
		mapgenPlaceOffset(fixed.x, memmap.Int32(0x5D4594, 1599508)),
		mapgenPlaceOffset(fixed.y, memmap.Int32(0x5D4594, 1599512)),
	}
	wallSize := [2]uint32{
		*memmap.PtrUint32(0x5D4594, 739980),
		*memmap.PtrUint32(0x5D4594, 739984),
	}
	return mapgenPlaceGeometry503B30{
		bounds:   bounds,
		delta:    delta,
		wallSize: wallSize,
		wallSpan: [2]float32{
			mapgenWallSpan(wallSize[0]),
			mapgenWallSpan(wallSize[1]),
		},
	}, true
}

func mapgenFinishScriptPayload503B30(delta [2]int32) {
	*memmap.PtrUint32(0x973F18, mapgenPlacedScriptCountOffset_97CB40)++
	ordinal := int32(legacyWords.mapgenPlacementOrdinal_97CB44)
	scriptCallbackQualifyCall542BF0(ordinal, delta[0], delta[1])

	current := (*byte)(memmap.PtrOff(0x973F18, 30760))
	previous := (*byte)(memmap.PtrOff(0x973F18, mapgenPreviousScriptPathOffset_97CBC0))
	merged := (*byte)(memmap.PtrOff(0x973F18, mapgenMergedScriptPathOffset_97D3C0))
	qualifyMapgenScriptFile(alloc.GoString(current), delta)
	if memmap.Uint32(0x5D4594, mapgenScriptMergeStartedOffset_75ADF0) != 0 {
		_ = ifs.Remove(alloc.GoString(previous))
		_ = ifs.Rename(alloc.GoString(merged), alloc.GoString(previous))
		MergeMapScriptFiles_541670(previous, current, merged)
	} else {
		*memmap.PtrUint32(0x5D4594, mapgenScriptMergeStartedOffset_75ADF0) = 1
		_ = ifs.Rename(alloc.GoString(current), alloc.GoString(merged))
	}
}

func mapgenPlaceRuntimeDeps503B30() mapgenPlaceDeps503B30 {
	return mapgenPlaceDeps503B30{
		fixCoords: func(at mapgenPlacePoint503B30) (mapgenPlacePoint503B30, bool) {
			var fixed mapgenWorldPoint
			ok := mapgenFixWorldCoords(&mapgenWorldPoint{x: at.x, y: at.y}, &fixed)
			return mapgenPlacePoint503B30{x: fixed.x, y: fixed.y}, ok
		},
		placementReady: func() bool {
			loaded := mapStaging.loadedArchiveIndex
			return loaded == mapArchive.selectedArchiveIndex && int32(loaded) != -1 &&
				mapStaging.placementFlag != 1
		},
		loadSelected: func() bool {
			return loadMapgenAreaRecord(int32(mapArchive.selectedArchiveIndex)) != 0
		},
		geometry: mapgenPlaceRuntimeGeometry503B30,
		storeGeometry: func(geometry mapgenPlaceGeometry503B30) {
			*memmap.PtrUint32(0x5D4594, 1599484) = geometry.wallSize[0]
			*memmap.PtrUint32(0x5D4594, 1599488) = geometry.wallSize[1]
			*memmap.PtrFloat32(0x5D4594, 1599492) = geometry.wallSpan[0]
			*memmap.PtrFloat32(0x5D4594, 1599496) = geometry.wallSpan[1]
		},
		placeTiles: func(delta [2]int32) bool {
			return placeMapgenStagedTiles(delta[0], delta[1]) != 0
		},
		placeWalls: func(delta [2]int32) bool {
			return placeMapgenStagedWalls(delta[0], delta[1]) != 0
		},
		placeWaypoints: func(delta [2]int32) bool {
			return placeMapgenStagedWaypoints(delta[0], delta[1]) != 0
		},
		placeObjects: func(delta [2]int32) bool {
			return placeMapgenStagedObjects(delta[0], delta[1]) != 0
		},
		prepareWaypoints: func() {
			GetServer().S().WPs.RenumberAndLinkPendingWaypoints_579D20()
		},
		markPendingWaypoints: func() {
			for wp := GetServer().S().WPs.FirstPendingWaypoint_579890(); wp != nil; wp = wp.Next() {
				wp.Flags |= 0x80000000
			}
		},
		fixupPendingObjects: func(bounds [4]int32) {
			origin := [2]uint32{uint32(bounds[0]), uint32(bounds[1])}
			next := interestingXferNative4D0010(
				&origin, int32(legacyAddressableWords.mapgenNextObjectExtent_97CB94), interestingXferRuntimeDeps4D0010(),
			)
			legacyAddressableWords.mapgenNextObjectExtent_97CB94 = uint32(next)
		},
		placeGroups: func(delta [2]int32) bool {
			return GetServer().PublishStagedMapGroups_504720(uint32(delta[0]), uint32(delta[1])) != 0
		},
		clearWaypointTempIDs: func() {
			for wp := GetServer().S().WPs.FirstPendingWaypoint_579890(); wp != nil; wp = wp.Next() {
				wp.OriginalIndex = 0
			}
		},
		clearObjectScriptIDs: func() {
			clearMapgenPendingScriptIDs_503B30(GetServer().S().Objs.Pending)
		},
		finalizeWaypoints: func() {
			GetServer().S().PublishPendingWaypoints_5799C0()
		},
		finalizePendingObjects: func() {
			GetServer().S().Objs.ObjectsClearPending()
		},
		markPlaced: func() {
			mapStaging.placementFlag = 1
		},
		hasScriptPayload: func() bool {
			return mapArchive.compiledScriptSize_75AE30 != 0
		},
		finishScriptPayload: mapgenFinishScriptPayload503B30,
		advancePlacementIndex: func() {
			legacyWords.mapgenPlacementOrdinal_97CB44++
		},
	}
}

var mapgenPlaceEntry503B30 = func(x, y float32) bool {
	return mapgenPlaceWithDeps503B30(
		mapgenPlacePoint503B30{x: x, y: y}, mapgenPlaceRuntimeDeps503B30(),
	)
}

// GAME.EXE 00503DDF clears ScriptID at PE32 +0x2C along the pending-object list.
func clearMapgenPendingScriptIDs_503B30(firstPendingObject *server.Object) {
	for object := firstPendingObject; object != nil; object = object.ObjNext {
		object.ScriptIDVal = 0
	}
}
