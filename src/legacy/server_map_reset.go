package legacy

import (
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	mapgenAreaNameOffset_5B74E4          = 0x5B74E4 - 0x587000
	polygonDraftVertexCountOffset_663EBC = 588072 // GAME.EXE 00420E2C grows the current editor vertex list.
)

const mapPolygonReleaseDataOffset_663EC0 = 588076 // GAME.EXE 00421444 checks whether to release polygon allocations.

const (
	MapCleanupDiscardPlayerState  = 0 // GAME.EXE 004D3234 uses this on server shutdown.
	MapCleanupPreservePlayerState = 1 // GAME.EXE 004D18DD uses this on a map change.
)

var mapgenLastWaypoint_833960, _ = alloc.New(unsafe.Pointer(nil))

// ClearLastGeneratedWaypoint_51D0E0 clears 00833960 at PE32 offset 0x11D0E0.
func ClearLastGeneratedWaypoint_51D0E0() {
	ClearLastGeneratedWaypointInWorld_51D0E0(nil)
}

func ClearLastGeneratedWaypointInWorld_51D0E0(world *server.Server) {
	setLastMapgenWaypoint(world, nil)
}

func ResetFloorStampPass_481410() {
	legacyAddressableWords.floorStampPass_5ACD44 = ^uint32(0)
}

func SetMapgenAreaName_4D42E0(name string) {
	if index := strings.IndexByte(name, 0); index >= 0 {
		name = name[:index]
	}
	dst := memmap.Slice(0x587000, mapgenAreaNameOffset_5B74E4)[:len(name)+1]
	copy(dst, name)
	dst[len(name)] = 0
}

func ClearSecretWalls_410730() { secretWallClearNative410730() }

// DeleteDepartingMapObjects_4E5BF0 keeps eligible world objects for any
// nonzero mode and tests for player pixies only in mode 1. GAME.EXE offset 0xE5BF0.
func DeleteDepartingMapObjects_4E5BF0(preservationMode int32) {
	DeleteDepartingMapObjectsInServer_4E5BF0(GetServer(), preservationMode)
}

// Deprecated: Use DeleteDepartingMapObjects_4E5BF0.
func CleanupObjectsForMapLoad_4E5BF0(keepOwned bool) {
	DeleteDepartingMapObjects_4E5BF0(int32(bool2int(keepOwned)))
}

func ResetMapPolygons_421B10() { resetMapPolygonStorage() }

func ResetMapPolygonsInWorld_421B10(world *server.Server) {
	table := mapPolygonsInWorld(world)
	if table.state == nil {
		ResetMapPolygons_421B10()
		return
	}
	data := table.state.Table
	if data == nil {
		return
	}
	for i := range data.Records {
		clearMapPolygonRecord(&data.Records[i])
	}
	for i := 1; i < len(data.Vertices); i++ {
		data.Vertices[i].Active = 0
	}
	clear(data.VertexIndices[:])
	clear(data.ScriptNames[:])
	clear(data.VertexRemaps)
	data.NextVertex, data.NextPolygon = 1, 1
}

func resetMapPolygonStorage() *mapPolygonVertexRemap {
	clearMapPolygonRecords_421430()
	clearMapPolygonVertexTable_421010()
	result := clearMapPolygonVertexRemaps_420C70()
	*memmap.PtrUint32(0x5D4594, mapPolygonReleaseDataOffset_663EC0) = 1
	*memmap.PtrUint16(0x5D4594, polygonDraftVertexCountOffset_663EBC) = 0
	return result
}

// ResetMapFloorTiles_4D14DD clears the two layers of each cell and releases
// its subtile lists. GAME.EXE PE32 file offset 0xD14DD.
func ResetMapFloorTiles_4D14DD() {
	ResetMapFloorTilesInWorld_4D14DD(nil)
}

func ResetMapFloorTilesInWorld_4D14DD(world *server.Server) {
	floorCache.valid = false
	const emptyTileIndex_4D14DF = 255
	grid := floorMapGridInWorld(world)
	if world == nil {
		grid = grid[:worldTileCapacity]
	}
	subtiles := floorSubtileFreeListInWorld(world)
	// The original advances through columns at the same row before moving down.
	for row := range grid {
		for _, column := range grid {
			tile := &column[row]
			tile.LayerFlags = 0
			tile.Upper.TileIndex = emptyTileIndex_4D14DF
			tile.Lower.TileIndex = emptyTileIndex_4D14DF
			subtiles.PutList(&tile.UpperEdges)
			subtiles.PutList(&tile.LowerEdges)
		}
	}
}

func FreeWorldFloorTiles_410FC0(world *server.Server) {
	ResetMapFloorTilesInWorld_4D14DD(world)
	if floorCache.world == world {
		floorCache.world, floorCache.bag = nil, nil
	}
	world.Floor.Free()
}

// Deprecated: Use ResetMapFloorTiles_4D14DD.
func Nox_xxx_mapSwitchLevel_4D12E0_tileFree() { ResetMapFloorTiles_4D14DD() }

// DeleteDepartingMapObjectsInServer_4E5BF0 walks the departing world's object and missile lists.
func DeleteDepartingMapObjectsInServer_4E5BF0(services Server, preservationMode int32) {
	world := services.S()
	cleanupObjectsForMapLoad_4E5BF0(int(preservationMode), objectCleanup4E5BF0Hooks{
		moonglowTypeInd: world.Types.MoonglowID,
		firstObject:     world.Objs.First,
		nextObject:      (*server.Object).Next,
		firstMissile: func() *server.Object {
			return world.Objs.MissileList
		},
		nextMissile: (*server.Object).Next,
		isOfflineMigratingMonster: func(obj *server.Object) bool {
			return IsOfflineMigratingMonsterInWorld_4E5B50(world, obj)
		},
		isCoopPlayerPixie: func(obj *server.Object) bool {
			return IsCoopPlayerPixieInWorld_4E5B80(world, obj)
		},
		delayedDelete: services.DelayedDelete,
	})
}

func clearMapPolygonRecords_421430() unsafe.Pointer {
	var result unsafe.Pointer
	release := memmap.Uint32(0x5D4594, mapPolygonReleaseDataOffset_663EC0) != 0
	for index := range mapPolygonCapacity {
		polygon := mapPolygonByIndex(uint32(index))
		address := unsafe.Pointer(polygon)
		data, vertices := mapPolygonScript(address), mapPolygonVertices(address)
		result = unsafe.Pointer(vertices)
		if release {
			alloc.FreeWithCRT(unsafe.Pointer(data))
			alloc.FreeWithCRT(result)
		}
		setMapPolygonScriptData(address, nil)
		setMapPolygonVertices(address, nil)
		clearMapPolygonRecord(polygon)
	}
	worldWordStorage.nextMapPolygonIndex_595BC0 = 1
	return result
}

func clearMapPolygonRecord(polygon *mapPolygonRecord) {
	polygon.DataMarker, polygon.VertexMarker = 0, 0
	polygon.VertexCount, polygon.Index, polygon.Active = 0, 0, 0
	polygon.Handlers[0].Func, polygon.Handlers[1].Func = -1, -1
}

func clearMapPolygonVertexTable_421010() unsafe.Pointer {
	for index := uint32(1); index < mapPolygonVertexCapacity; index++ {
		mapPolygonVertexByIndex(index).Active = 0
	}
	legacyWords.nextMapPolygonVertexIndex_595BC4 = 1
	firstPolygon := mapPolygonByIndex(0)
	return unsafe.Add(unsafe.Pointer(firstPolygon), 12)
}
