package legacy

import (
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	randomMapNameOffset = 197860
	polygonDraftCount   = 588072
)

var mapgenLastWaypoint, _ = alloc.New(unsafe.Pointer(nil))

func ClearLastGeneratedWaypoint_51D0E0() {
	storeForeignPointer(unsafe.Pointer(mapgenLastWaypoint), nil)
}

func ResetFloorStampPass_481410() {
	legacyAddressableWords.floorStampPass_5ACD44 = ^uint32(0)
}

func Sub_4D42E0(name string) {
	if index := strings.IndexByte(name, 0); index >= 0 {
		name = name[:index]
	}
	dst := memmap.Slice(0x587000, randomMapNameOffset)[:len(name)+1]
	copy(dst, name)
	dst[len(name)] = 0
}

func Sub_410730() { secretWallClearNative410730() }

func Sub_4E5BF0(keepOwned bool) {
	cleanupObjectsForMapLoadRuntime_4E5BF0(bool2int(keepOwned))
}

func Sub_421B10() { resetMapPolygonStorage() }

func resetMapPolygonStorage() *mapAngleRemap {
	clearMapPolygonRecords()
	clearMapPolygonAngles()
	result := clearMapAngleRemaps()
	*memmap.PtrUint32(0x5D4594, 588076) = 1
	*memmap.PtrUint16(0x5D4594, polygonDraftCount) = 0
	return result
}

func Nox_xxx_mapSwitchLevel_4D12E0_tileFree() {
	floorCache.valid = false
	count := int(worldTileCapacity411160())
	rows := unsafe.Slice((**worldTileCell411160)(worldOwnerStorage.tile_coordinates), count)
	for column := range count {
		offset := uintptr(column) * unsafe.Sizeof(worldTileCell411160{})
		for _, row := range rows {
			tile := (*worldTileCell411160)(unsafe.Add(unsafe.Pointer(row), offset))
			tile.LayerFlags, tile.UpperTileIndex, tile.LowerTileIndex = 0, 255, 255
			freeFloorSubtiles(&tile.UpperEdges)
			freeFloorSubtiles(&tile.LowerEdges)
		}
	}
}

func cleanupObjectsForMapLoadRuntime_4E5BF0(mode int) {
	srv := GetServer()
	s := srv.S()
	cleanupObjectsForMapLoad_4E5BF0(mode, objectCleanup4E5BF0Hooks{
		moonglowTypeInd: func() int {
			return s.Types.MoonglowID()
		},
		firstObject: func() *server.Object {
			return s.Objs.First()
		},
		nextObject: func(obj *server.Object) *server.Object {
			return obj.Next()
		},
		firstMissile: func() *server.Object {
			return s.Objs.MissileList
		},
		nextMissile: func(obj *server.Object) *server.Object {
			return obj.Next()
		},
		isOfflineMigratingMonster: objectIsUnit_4E5B50,
		isCoopPlayerPixie:         objectIsCoopPlayerPixieRuntime_4E5B80,
		delayedDelete:             srv.DelayedDelete,
	})
}

func clearMapPolygonRecords() unsafe.Pointer {
	var result unsafe.Pointer
	release := memmap.Uint32(0x5D4594, 588076) != 0
	for index := range mapPolygonCapacity {
		polygon := mapPolygonByIndex(uint32(index))
		address := unsafe.Pointer(polygon)
		data, vertices := mapPolygonScript(address), mapPolygonVertices(address)
		result = unsafe.Pointer(vertices)
		if release {
			alloc.FreeWithCRT(data)
			alloc.FreeWithCRT(result)
		}
		setMapPolygonScriptData(address, nil)
		setMapPolygonVertices(address, nil)
		polygon.VertexCount, polygon.Index, polygon.Active = 0, 0, 0
		polygon.Handlers[0].Func, polygon.Handlers[1].Func = -1, -1
	}
	worldWordStorage.next_polygon_index = 1
	return result
}

func clearMapPolygonAngles() unsafe.Pointer {
	for index := uint32(1); index < mapPolygonAngleCapacity; index++ {
		mapAngleByIndex(index).Active = 0
	}
	legacyWords.nox_xxx_polygonNextAngle_587000_60356 = 1
	firstPolygon := mapPolygonByIndex(0)
	return unsafe.Add(unsafe.Pointer(firstPolygon), 12)
}
