package legacy

import (
	"fmt"
	"io"
	"math"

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
	wallOrigin := [2]uint32{origin.column, origin.row}
	west := stagedMapBoundsInWorld(world).West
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

func restorePrefabScriptForPlacement(stage *server.MapgenStaging, path string) error {
	if uint64(len(stage.ScriptPayload)) != uint64(stage.ScriptSize) {
		return fmt.Errorf("incomplete prefab script: %d of %d bytes", len(stage.ScriptPayload), stage.ScriptSize)
	}
	file, err := ifs.Create(path)
	if err != nil {
		return err
	}
	n, err := file.Write(stage.ScriptPayload)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if n != len(stage.ScriptPayload) {
		return io.ErrShortWrite
	}
	return closeErr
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
			*stagedMapWallOrigin_75AD90() = geometry.wallOrigin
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
			next := interestingXferNative4D0010(
				&origin, int32(mapgenTileState_97CB60().nextObjectExtent), interestingXferRuntimeDepsInWorld_4D0010(world),
			)
			mapgenTileState_97CB60().nextObjectExtent = uint32(next)
		},
		placeGroups: func(delta [2]int32) bool {
			host := mapgenHostInWorld(world)
			if host == nil {
				return world != nil && world.MapGroups.StagedGroups == nil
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
			qualify := scriptCallbackQualifyCall542BF0
			if world != nil {
				path := alloc.GoString((*byte)(memmap.PtrOff(0x973F18, mapgenCurrentScriptPathOffset_97B740)))
				if err := restorePrefabScriptForPlacement(&world.MapgenStaging, path); err != nil {
					mapLog.Printf("cannot restore prefab script: %v", err)
					return
				}
				qualify = func(ordinal, x, y int32) {
					scriptCallbackQualifyInWorld_542BF0(ordinal, x, y, world)
				}
			}
			mapgenFinishScriptPayload503B30(delta, mapgenPlaceScriptOps503B30{
				qualify: qualify,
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
