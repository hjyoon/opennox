package legacy

import (
	"fmt"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const (
	mapWallOriginXOffset_689020       = 0x689020 - 0x5D4594
	mapWallOriginYOffset_689024       = 0x689024 - 0x5D4594
	mapTransferFlagsOffset_68902C     = 0x68902C - 0x5D4594
	savedMapMinimumWallXOffset_833968 = 0x833968 - 0x5D4594
	savedMapMinimumWallYOffset_83396C = 0x83396C - 0x5D4594
)

type mapWallGridOriginPE32 = ntype.MapWallGridOrigin

var _ [8]byte = [unsafe.Sizeof(mapWallGridOriginPE32{})]byte{}
var _ [mapWallOriginYOffset_689024 - mapWallOriginXOffset_689020]byte = [unsafe.Offsetof(mapWallGridOriginPE32{}.Row)]byte{}

func mapWallGridOrigin_426A70() *mapWallGridOriginPE32 {
	return memmap.PtrT[mapWallGridOriginPE32](0x5D4594, mapWallOriginXOffset_689020)
}

func mapWallGridOriginInWorld_426A70(world *server.Server) *mapWallGridOriginPE32 {
	if usesSharedMapState(world) {
		return mapWallGridOrigin_426A70()
	}
	return &world.Map.WallOrigin
}

func savedMapMinimumWallOrigin_833968() *mapWallGridOriginPE32 {
	return memmap.PtrT[mapWallGridOriginPE32](0x5D4594, savedMapMinimumWallXOffset_833968)
}

func Nox_server_mapRWMapInfo_42A6E0(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	return ReadWriteMapInfoInWorld_42A6E0(cf, region, nil)
}

func ReadWriteMapInfoInWorld_42A6E0(cf *cryptfile.CryptFile, _ *ntype.MapRegionCorners, world *server.Server) error {
	if cf == nil {
		cf = cryptfile.Global()
	}
	return ReadWriteMapMetadata_42A6E0(cf, MapMetadataInWorld_974880(world))
}

func ReadWriteMapGroups_505C30(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	return ReadWriteMapGroupsInWorld_505C30(cf, region, nil)
}

func ReadWriteMapGroupsInWorld_505C30(cf *cryptfile.CryptFile, _ *ntype.MapRegionCorners, world *server.Server) error {
	if cf == nil {
		return fmt.Errorf("%s: nil crypt file", caller(0))
	}
	s := mapgenServerInWorld(world)
	if !cf.ReadOnly() {
		return writeMapGroups_505C7F(cf, s.MapGroups.GetFirstMapGroup())
	}
	hooks := mapGroupReadHooks505C30{}
	if s.CurrentMapFilename_409B30 != nil {
		hooks.currentMap = s.CurrentMapFilename_409B30()
	}
	hooks.skip = memmap.Uint32(0x5D4594, mapTransferFlagsOffset_68902C)&4 != 0
	if noxflags.HasGame(noxflags.GameMapGeneration) {
		hooks.addGroup = func(name string, index uint32, kind server.MapGroupKind) {
			s.MapGroups.StageMapGroup_504600(name, index, uint8(kind))
		}
		hooks.addItem = func(index uint32, _ server.MapGroupKind, item mapGroupItemRecord505C30) {
			s.MapGroups.AddStagedMapGroupItem_5046A0([]uint32{item.indexOrWallX, item.wallY}, index)
		}
	} else {
		if noxflags.HasGame(noxflags.GameHost | noxflags.GameMapEditor) {
			hooks.addGroup = func(name string, index uint32, kind server.MapGroupKind) {
				s.MapGroups.MapLoadAddGroup57C0C0(name, index, byte(kind))
			}
		}
		hooks.addItem = func(index uint32, _ server.MapGroupKind, item mapGroupItemRecord505C30) {
			s.MapGroups.AddMapGroupItem_57C130([]uint32{item.indexOrWallX, item.wallY}, index)
		}
	}
	return readMapGroups_505D9F(cf, hooks)
}

func Nox_server_mapRWAmbientData_429200(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	return ReadWriteMapAmbientSectionInWorld_429200(cf, region, nil)
}

func ReadWriteMapAmbientSectionInWorld_429200(cf *cryptfile.CryptFile, _ *ntype.MapRegionCorners, world *server.Server) error {
	if cf == nil {
		cf = cryptfile.Global()
	}
	if usesSharedMapState(world) {
		return ReadWriteMapAmbientData_429200(cf, func(color [3]uint32) {
			setRenderLightColor4349C0(&color)
		})
	}
	return ReadWriteMapAmbientDataInWorld_429200(cf, nil, world)
}

func Nox_server_mapRWObjectTOC_428B30(cf *cryptfile.CryptFile, _ *ntype.MapRegionCorners) error {
	return ReadWriteMapObjectTypeTOC_428B30(cf, nil)
}

// MapRegionBounds_428170 stores signed minX, minY, maxX and maxY in four
// PE32 DWORDs. GAME.EXE file offset 0x28170.
func MapRegionBounds_428170(region, bounds unsafe.Pointer) {
	*(*ntype.MapRegionBounds)(bounds) = MapRegionBoundsForCorners_428170((*ntype.MapRegionCorners)(region))
}

// CenterDrawableMapCoordinate_51DF2C places a drawable on the half-pixel
// center used by GAME.EXE when saving client-only map objects.
// PE32 file offsets 0x11DF2C and 0x11DF38.
func CenterDrawableMapCoordinate_51DF2C(coordinate int32) float32 {
	return storeFloat32TowardZero(float64(coordinate) + 0.5)
}

// SetMapWallOrigin_426A80 publishes the two wall-origin words from the map header.
// GAME.EXE PE32 file offset 0x26A80.
func SetMapWallOrigin_426A80(column, row uint32) {
	setMapWallOrigin_426A80(&mapWallGridOriginPE32{Column: column, Row: row})
}

// SetMapWallOriginInWorld_426A80 publishes a complete header to its world.
func SetMapWallOriginInWorld_426A80(world *server.Server, origin ntype.MapWallGridOrigin) {
	*mapWallGridOriginInWorld_426A70(world) = origin
}

func setMapWallOrigin_426A80(source *mapWallGridOriginPE32) {
	destination := mapWallGridOrigin_426A70()
	// GAME.EXE 00426A86 stores the column before loading the row.
	destination.Column = source.Column
	destination.Row = source.Row
}

// Deprecated: Use SetMapWallOrigin_426A80.
func SetMapWallOffset(column, row uint32) { SetMapWallOrigin_426A80(column, row) }

func setRenderLightColor4349C0(arr *[3]uint32) {
	GetClient().R2().Data().SetLightColor_434990(noxrender.RGB{
		R: int(arr[0]),
		G: int(arr[1]),
		B: int(arr[2]),
	})
}
