package legacy

import (
	"math"

	"github.com/opennox/opennox/v1/common/ntype"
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

func mapgenSelectedPlaceExtents503B30(world *server.Server) (width, height float32, ok bool) {
	selected := selectedMapgenArchiveIndex(world)
	if world != nil {
		if selected >= uint32(len(world.MapgenWorkspace.Archive)) {
			return 0, 0, false
		}
		entry := world.MapgenWorkspace.Archive[selected]
		return math.Float32frombits(entry.WidthBits), math.Float32frombits(entry.HeightBits), true
	}
	if mapArchive.archiveRecords == nil || selected >= mapArchive.archiveRecordCount {
		return 0, 0, false
	}
	record := mapgenArchiveRecordAt(selected)
	return record.width(), record.height(), true
}

func mapgenPlaceRuntimeGeometry503B30(at, fixed mapgenWorldPoint, fixCoords mapgenPlaceTransform503B30, world *server.Server) (mapgenPlaceGeometry503B30, bool) {
	var corners ntype.MapRegionCorners
	bounds, ok := buildMapgenPlaceBoundsWithExtents_503B8A(&at, &fixed, &corners, func() (float32, float32, bool) {
		return mapgenSelectedPlaceExtents503B30(world)
	}, fixCoords)
	if !ok {
		return mapgenPlaceGeometry503B30{}, false
	}
	origin := stagedMapSourceWallOriginInWorld(world)
	wallOrigin := [2]uint32{origin.Column, origin.Row}
	west := stagedMapBoundsInWorld(world).West
	return mapgenPlaceGeometry503B30{
		bounds: bounds,
		delta: [2]int32{
			mapgenPlaceOffset_503CEC(fixed.x, west.X),
			mapgenPlaceOffset_503CEC(fixed.y, west.Y),
		},
		wallOrigin: stagedMapWallOriginPE32{
			grid:  wallOrigin,
			world: [2]float32{mapgenWallSpan_503CB4(wallOrigin[0]), mapgenWallSpan_503CB4(wallOrigin[1])},
		},
	}, true
}

func mapgenPlaceRuntimeDeps503B30(world *server.Server) mapgenPlaceDeps503B30 {
	return mapgenPlaceDeps503B30{
		fixCoords:      fixMapgenPlaceCoords503B30,
		placementReady: func() bool { return mapgenStagedArchiveReadyInWorld(world) },
		loadSelected: func() bool {
			return loadMapgenAreaRecordInWorld_503830(int32(selectedMapgenArchiveIndex(world)), world) != 0
		},
		geometry: func(at, fixed mapgenWorldPoint, fixCoords mapgenPlaceTransform503B30) (mapgenPlaceGeometry503B30, bool) {
			return mapgenPlaceRuntimeGeometry503B30(at, fixed, fixCoords, world)
		},
		storeGeometry: func(geometry mapgenPlaceGeometry503B30) {
			if world == nil {
				*stagedMapWallOrigin_75AD90() = geometry.wallOrigin
			}
		},
		placeTiles: func(delta [2]int32) bool {
			return placeMapgenStagedTiles(delta[0], delta[1], world) != 0
		},
		placeWalls: func(delta [2]int32) bool {
			return placeMapgenStagedWalls(delta[0], delta[1], world) != 0
		},
		placeWaypoints: func(delta [2]int32) bool {
			return placeMapgenStagedWaypointsInWorld_504560(delta[0], delta[1], world) != 0
		},
		placeObjects: func(delta [2]int32) bool {
			return placeMapgenStagedObjectsInWorld_504910(delta[0], delta[1], world) != 0
		},
		prepareWaypoints: func() {
			mapgenServerInWorld(world).WPs.RenumberAndLinkPendingWaypoints_579D20()
		},
		markPendingWaypoints: func() {
			for wp := mapgenServerInWorld(world).WPs.FirstPendingWaypoint_579890(); wp != nil; wp = wp.Next() {
				wp.Flags |= 0x80000000
			}
		},
		fixupPendingObjects: func(bounds ntype.MapRegionBounds) {
			origin := [2]uint32{uint32(bounds.Min.X), uint32(bounds.Min.Y)}
			_, nextExtent := mapgenObjectPlacementWords(world)
			next := interestingXferNative4D0010(
				&origin, int32(*nextExtent), interestingXferRuntimeDepsInWorld_4D0010(world),
			)
			*nextExtent = uint32(next)
		},
		placeGroups: func(delta [2]int32) bool {
			host := serverHostInWorld(world)
			if host == nil {
				return world != nil && world.MapGroups.StagedGroups == nil
			}
			if world != nil {
				return host.PublishStagedMapGroupsInWorld_504720(uint32(delta[0]), uint32(delta[1])) != 0
			}
			return host.PublishStagedMapGroups_504720(uint32(delta[0]), uint32(delta[1])) != 0
		},
		clearWaypointTempIDs: func() {
			for wp := mapgenServerInWorld(world).WPs.FirstPendingWaypoint_579890(); wp != nil; wp = wp.Next() {
				wp.OriginalIndex = 0
			}
		},
		clearObjectScriptIDs: func() {
			clearMapgenPendingScriptIDs_503B30(mapgenServerInWorld(world).Objs.Pending)
		},
		finalizeWaypoints: func() {
			mapgenServerInWorld(world).PublishPendingWaypoints_5799C0()
		},
		finalizePendingObjects: func() {
			mapgenServerInWorld(world).Objs.ObjectsClearPending()
		},
		markPlaced: func() {
			*stagedPlacementFlagInWorld(world) = 1
		},
		hasScriptPayload: func() bool {
			if world != nil {
				return world.MapgenStaging.ScriptSize != 0
			}
			return mapArchive.compiledScriptSize_75AE30 != 0
		},
		finishScriptPayload: func(delta [2]int32) {
			mapgenFinishScriptPayloadInWorld_503B30(delta, world)
		},
		advancePlacementIndex: func() {
			if world != nil {
				world.MapgenWorkspace.Script.PlacementOrdinal++
			} else {
				legacyWords.mapgenPlacementOrdinal_97CB44++
			}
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
