package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Nox_player_polygon_check_data is the packed 140-byte polygon record.
type Nox_player_polygon_check_data struct {
	Words [35]uint32
}

const (
	MapPolygonIndexWord              = 20 // PE32 offset 0x50. Read when comparing the selected polygon at 00421D41.
	MapPolygonActiveWord             = 21 // PE32 offset 0x54. Checked before the monster's exit callback at 00422109.
	MapPolygonMinXWord               = 22 // PE32 offset 0x58. Bounds passed to the rectangle test at 00421F55.
	MapPolygonMinYWord               = 23 // PE32 offset 0x5C. Second bound in the rectangle.
	MapPolygonMaxXWord               = 24 // PE32 offset 0x60. Third bound in the rectangle.
	MapPolygonMaxYWord               = 25 // PE32 offset 0x64. Fourth bound in the rectangle.
	MapPolygonLightColorWord         = 26 // PE32 offset 0x68. RGB bytes read starting at 00421C47.
	MapPolygonEnterHandlerWord       = 28 // PE32 offset 0x70. Enter callback passed at 00421E58.
	MapPolygonEnterFunctionWord      = 29 // PE32 offset 0x74. Enter script function tested at 00421E39.
	MapPolygonExitHandlerWord        = 30 // PE32 offset 0x78. Exit callback passed at 00421EE7.
	MapPolygonExitFunctionWord       = 31 // PE32 offset 0x7C. Exit script function tested at 00422114.
	MapPolygonVertexCountAndZoneWord = 32 // PE32 offset 0x80. The vertex count is in the low word and the audio zone is at 0x82.
	MapPolygonFlagsWord              = 33 // PE32 offset 0x84. The secret flag is tested at 00421DA4.
	MapPolygonVisitedPlayersWord     = 34 // PE32 offset 0x88. The visiting player's slot bit is set at 00421E4E.
	MapPolygonAudioZoneShift         = 16 // The zone byte at 0x82 is two bytes into the word.
	MapPolygonSecretFlag             = 1  // 00421E2D clears this bit after revealing the secret.
)

type Nox_polygon_angle_data = server.MapPolygonVertex

const (
	mapPolygonVersion        = 4
	mapPolygonVertexCapacity = server.MapPolygonVertexCapacity
	mapPolygonCapacity       = server.MapPolygonCapacity
)

type mapPolygonScriptNames = server.MapPolygonScriptNames

// The map polygon table keeps its fixed-width records. Data and vertex
// allocations live in the existing native sidecars keyed by record address.
type mapPolygonRecord = server.MapPolygonRecord

var _ = [1]struct{}{}[unsafe.Sizeof(Nox_player_polygon_check_data{})-unsafe.Sizeof(mapPolygonRecord{})]

const (
	MapPolygonTableOffset_65B2B8       = 552228 // GAME.EXE 004214BB selects a 140-byte polygon record.
	mapPolygonVertexTableOffset_6572B8 = 535844 // GAME.EXE 00421037 selects a 16-byte vertex record.
)

var _ [MapPolygonTableOffset_65B2B8 - mapPolygonVertexTableOffset_6572B8]byte = [mapPolygonVertexCapacity * unsafe.Sizeof(Nox_polygon_angle_data{})]byte{}

var (
	mapPolygonScriptData [mapPolygonCapacity]*mapPolygonScriptNames
	mapPolygonVertexData [mapPolygonCapacity]*uint32
)

func mapPolygonIndex(polygon unsafe.Pointer) (int, bool) {
	start := uintptr(memmap.PtrOff(0x5D4594, MapPolygonTableOffset_65B2B8))
	offset := uintptr(polygon) - start
	size := unsafe.Sizeof(mapPolygonRecord{})
	index := offset / size
	return int(index), offset%size == 0 && index < mapPolygonCapacity
}

func mapPolygonByIndex(index uint32) *mapPolygonRecord {
	return memmap.PtrT[mapPolygonRecord](0x5D4594, uintptr(MapPolygonTableOffset_65B2B8+int32(index)*int32(unsafe.Sizeof(mapPolygonRecord{}))))
}

func mapPolygonVertexByIndex(index uint32) *Nox_polygon_angle_data {
	return memmap.PtrT[Nox_polygon_angle_data](0x5D4594, uintptr(mapPolygonVertexTableOffset_6572B8+int32(index)*int32(unsafe.Sizeof(Nox_polygon_angle_data{}))))
}

func mapPolygonVertices(polygon unsafe.Pointer) *uint32 {
	if index, ok := mapPolygonIndex(polygon); ok {
		return mapPolygonVertexData[index]
	}
	return nil
}
