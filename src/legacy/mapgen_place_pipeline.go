package legacy

import (
	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mapgenPlaceGeometry503B30 struct {
	bounds     ntype.MapRegionBounds
	delta      [2]int32
	wallOrigin stagedMapWallOriginPE32
}

type mapgenPlaceTransform503B30 func(mapgenWorldPoint) (mapgenWorldPoint, bool)

type mapgenPlaceDeps503B30 struct {
	fixCoords              mapgenPlaceTransform503B30
	placementReady         func() bool
	loadSelected           func() bool
	geometry               func(mapgenWorldPoint, mapgenWorldPoint, mapgenPlaceTransform503B30) (mapgenPlaceGeometry503B30, bool)
	storeGeometry          func(mapgenPlaceGeometry503B30)
	placeTiles             func([2]int32) bool
	placeWalls             func([2]int32) bool
	placeWaypoints         func([2]int32) bool
	placeObjects           func([2]int32) bool
	prepareWaypoints       func()
	markPendingWaypoints   func()
	fixupPendingObjects    func(ntype.MapRegionBounds)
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
func mapgenPlaceWithDeps503B30(at mapgenWorldPoint, deps mapgenPlaceDeps503B30) bool {
	fixed, ok := deps.fixCoords(at)
	if !ok {
		return false
	}
	if !deps.placementReady() && !deps.loadSelected() {
		return false
	}
	geometry, ok := deps.geometry(at, fixed, deps.fixCoords)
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
	hasScriptPayload := deps.hasScriptPayload()
	deps.markPlaced()
	if hasScriptPayload {
		deps.finishScriptPayload(geometry.delta)
	}
	deps.advancePlacementIndex()
	return true
}

func fixMapgenPlaceCoords503B30(at mapgenWorldPoint) (mapgenWorldPoint, bool) {
	var fixed mapgenWorldPoint
	ok := mapgenFixWorldCoords_4D3D90(&at, &fixed)
	return fixed, ok
}

func mapgenSelectedPlaceExtents503B30() (width, height float32, ok bool) {
	selected := mapgenTileState_97CB60().selectedArchiveIndex
	if mapArchive.archiveRecords == nil || selected >= mapArchive.archiveRecordCount {
		return 0, 0, false
	}
	record := mapgenArchiveRecordAt(selected)
	return record.width(), record.height(), true
}

func mapgenPlaceRuntimeGeometry503B30(at, fixed mapgenWorldPoint, fixCoords mapgenPlaceTransform503B30) (mapgenPlaceGeometry503B30, bool) {
	var corners ntype.MapRegionCorners
	bounds, ok := buildMapgenPlaceBoundsWithExtents_503B8A(&at, &fixed, &corners, mapgenSelectedPlaceExtents503B30, fixCoords)
	if !ok {
		return mapgenPlaceGeometry503B30{}, false
	}
	origin := mapWallGridOrigin_426A70()
	wallOrigin := [2]uint32{origin.column, origin.row}
	west := stagedMapBounds_75ADA0().West
	return mapgenPlaceGeometry503B30{
		bounds: bounds,
		delta: [2]int32{
			mapgenPlaceOffset(fixed.x, west.X),
			mapgenPlaceOffset(fixed.y, west.Y),
		},
		wallOrigin: stagedMapWallOriginPE32{
			grid:  wallOrigin,
			world: [2]float32{mapgenWallSpan(wallOrigin[0]), mapgenWallSpan(wallOrigin[1])},
		},
	}, true
}

type mapgenPlaceScriptOps503B30 struct {
	qualify func(int32, int32, int32)
	rewrite func(string, [2]int32) bool
	remove  func(string) error
	rename  func(string, string) error
	merge   func(previous, current, merged *byte) int
}

func mapgenFinishScriptPayload503B30(delta [2]int32, ops mapgenPlaceScriptOps503B30) {
	*memmap.PtrUint32(0x973F18, mapgenPlacedScriptCountOffset_97CB40)++
	ordinal := int32(legacyWords.mapgenPlacementOrdinal_97CB44)
	ops.qualify(ordinal, delta[0], delta[1])

	current := (*byte)(memmap.PtrOff(0x973F18, mapgenCurrentScriptPathOffset_97B740))
	previous := (*byte)(memmap.PtrOff(0x973F18, mapgenPreviousScriptPathOffset_97CBC0))
	merged := (*byte)(memmap.PtrOff(0x973F18, mapgenMergedScriptPathOffset_97D3C0))
	ops.rewrite(alloc.GoString(current), delta)
	mergeStarted := memmap.PtrUint32(0x5D4594, mapgenScriptMergeStartedOffset_75ADF0)
	if *mergeStarted == 0 {
		*mergeStarted = 1
		_ = ops.rename(alloc.GoString(current), alloc.GoString(merged))
		return
	}
	_ = ops.remove(alloc.GoString(previous))
	_ = ops.rename(alloc.GoString(merged), alloc.GoString(previous))
	ops.merge(previous, current, merged)
}

func mapgenPlaceRuntimeDeps503B30(world *server.Server) mapgenPlaceDeps503B30 {
	return mapgenPlaceDeps503B30{
		fixCoords:      fixMapgenPlaceCoords503B30,
		placementReady: mapgenStagedArchiveReady,
		loadSelected: func() bool {
			return loadMapgenAreaRecord(int32(mapgenTileState_97CB60().selectedArchiveIndex)) != 0
		},
		geometry: mapgenPlaceRuntimeGeometry503B30,
		storeGeometry: func(geometry mapgenPlaceGeometry503B30) {
			*stagedMapWallOrigin_75AD90() = geometry.wallOrigin
		},
		placeTiles: func(delta [2]int32) bool {
			return placeMapgenStagedTiles(delta[0], delta[1], world) != 0
		},
		placeWalls: func(delta [2]int32) bool {
			return placeMapgenStagedWalls(delta[0], delta[1], world) != 0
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
		fixupPendingObjects: func(bounds ntype.MapRegionBounds) {
			origin := [2]uint32{uint32(bounds.Min.X), uint32(bounds.Min.Y)}
			next := interestingXferNative4D0010(
				&origin, int32(mapgenTileState_97CB60().nextObjectExtent), interestingXferRuntimeDeps4D0010(),
			)
			mapgenTileState_97CB60().nextObjectExtent = uint32(next)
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
		finishScriptPayload: func(delta [2]int32) {
			mapgenFinishScriptPayload503B30(delta, mapgenPlaceScriptOps503B30{
				qualify: scriptCallbackQualifyCall542BF0,
				rewrite: qualifyMapgenScriptFile,
				remove:  ifs.Remove,
				rename:  ifs.Rename,
				merge: func(previous, current, merged *byte) int {
					return MergeMapScriptFiles_541670(previous, current, merged)
				},
			})
		},
		advancePlacementIndex: func() {
			legacyWords.mapgenPlacementOrdinal_97CB44++
		},
	}
}

func placeMapgenArea_503B30(x, y float32, world *server.Server) bool {
	return mapgenPlaceWithDeps503B30(
		mapgenWorldPoint{x: x, y: y}, mapgenPlaceRuntimeDeps503B30(world),
	)
}

// GAME.EXE 00503DDF clears ScriptID at PE32 +0x2C along the pending-object list.
func clearMapgenPendingScriptIDs_503B30(firstPendingObject *server.Object) {
	for object := firstPendingObject; object != nil; object = object.ObjNext {
		object.ScriptIDVal = 0
	}
}
