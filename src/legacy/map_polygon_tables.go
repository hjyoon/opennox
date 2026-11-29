package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type Nox_player_polygon_check_data struct {
	Field_0 [35]uint32
}

type Nox_polygon_angle_data struct {
	Index  uint32
	X      float32
	Y      float32
	Active uint32
}

const (
	mapPolygonVersion       = 4
	mapPolygonAngleCapacity = (552228 - 535844) / 16
	mapPolygonCapacity      = 255
)

// The map polygon table keeps its fixed-width records. Data and vertex
// allocations live in the existing native sidecars keyed by record address.
type mapPolygonRecord struct {
	DataMarker   uint32
	Name         [76]byte
	Index        uint32
	Active       uint32
	Bounds       [4]int32
	Color        [3]byte
	_            byte
	VertexMarker uint32
	Handlers     [2]server.ScriptCallback
	VertexCount  uint16
	AudioZone    byte
	_            byte
	Flags        uint32
	Visited      uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(Nox_player_polygon_check_data{})-unsafe.Sizeof(mapPolygonRecord{})]

const (
	mapPolygonTableBase = 552228
	mapAngleTableBase   = 535844
)

var (
	mapPolygonScriptData [mapPolygonCapacity]unsafe.Pointer
	mapPolygonVertexData [mapPolygonCapacity]*uint32
)

func mapPolygonIndex(polygon unsafe.Pointer) (int, bool) {
	start := uintptr(memmap.PtrOff(0x5D4594, mapPolygonTableBase))
	offset := uintptr(polygon) - start
	size := unsafe.Sizeof(mapPolygonRecord{})
	index := offset / size
	return int(index), offset%size == 0 && index < mapPolygonCapacity
}

func mapPolygonByIndex(index uint32) *mapPolygonRecord {
	return memmap.PtrT[mapPolygonRecord](0x5D4594, uintptr(mapPolygonTableBase+int32(index)*int32(unsafe.Sizeof(mapPolygonRecord{}))))
}

func mapAngleByIndex(index uint32) *Nox_polygon_angle_data {
	return memmap.PtrT[Nox_polygon_angle_data](0x5D4594, uintptr(mapAngleTableBase+int32(index)*int32(unsafe.Sizeof(Nox_polygon_angle_data{}))))
}

func mapPolygonVertices(polygon unsafe.Pointer) *uint32 {
	if index, ok := mapPolygonIndex(polygon); ok {
		return mapPolygonVertexData[index]
	}
	return nil
}
