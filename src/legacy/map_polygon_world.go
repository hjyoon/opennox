package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// mapPolygonTable selects the world store or the active game's ABI tables.
type mapPolygonTable struct {
	state *server.MapPolygonState
}

func mapPolygonsInWorld(world *server.Server) mapPolygonTable {
	if usesSharedMapState(world) {
		return mapPolygonTable{}
	}
	return mapPolygonTable{state: &world.Map.Polygons}
}

func MapPolygonByIDInWorld_4214A0(world *server.Server, id uint32) *Nox_player_polygon_check_data {
	if id >= mapPolygonCapacity {
		return nil
	}
	return (*Nox_player_polygon_check_data)(unsafe.Pointer(mapPolygonsInWorld(world).record(id)))
}

func FindMapPolygonAtInWorld_4217B0(world *server.Server, point [2]int32, previous uint32) *Nox_player_polygon_check_data {
	return (*Nox_player_polygon_check_data)(unsafe.Pointer(mapPolygonsInWorld(world).findAt(&point, previous, false)))
}

func FindScriptedPolygonAtInWorld_421F10(world *server.Server, point [2]int32, previous uint32) *Nox_player_polygon_check_data {
	return (*Nox_player_polygon_check_data)(unsafe.Pointer(mapPolygonsInWorld(world).findAt(&point, previous, true)))
}

func (t mapPolygonTable) record(index uint32) *mapPolygonRecord {
	if t.state == nil {
		return mapPolygonByIndex(index)
	}
	if t.state.Table == nil || index >= mapPolygonCapacity {
		return nil
	}
	return &t.state.Table.Records[index]
}

func (t mapPolygonTable) recordLimit() uint32 {
	if t.state == nil {
		return worldWordStorage.nextMapPolygonIndex_595BC0
	}
	if t.state.Table == nil {
		return 1
	}
	return t.state.Table.NextPolygon
}

func (t mapPolygonTable) nextRecord(index uint32) (*mapPolygonRecord, uint32) {
	for limit := t.recordLimit(); index < limit; index++ {
		if polygon := t.record(index); polygon.Active != 0 {
			return polygon, index
		}
	}
	return nil, 0
}

func (t mapPolygonTable) newRecord() (*mapPolygonRecord, uint32) {
	if t.state == nil {
		return newMapPolygon_421230(), 0
	}
	data := t.state.EnsureTable()
	index := uint32(1)
	for index < data.NextPolygon && data.Records[index].Active != 0 {
		index++
	}
	if index >= mapPolygonCapacity {
		return nil, 0
	}
	if index == data.NextPolygon {
		data.NextPolygon++
	}
	polygon := &data.Records[index]
	data.VertexIndices[index], data.ScriptNames[index] = nil, nil
	if noxflags.HasGame(noxflags.GameMapEditor) {
		data.ScriptNames[index] = new(mapPolygonScriptNames)
	}
	initializeMapPolygon(polygon, index)
	return polygon, index
}

func (t mapPolygonTable) vertex(index uint32) *Nox_polygon_angle_data {
	if t.state == nil {
		return mapPolygonVertexByIndex(index)
	}
	return &t.state.Table.Vertices[index]
}

func (t mapPolygonTable) setVertex(index, original uint32, x, y float32) *Nox_polygon_angle_data {
	if t.state == nil {
		return SetMapPolygonVertex_420D40(x, y, index, original)
	}
	data := t.state.EnsureTable()
	if original != 0 {
		if data.VertexRemaps == nil {
			data.VertexRemaps = make(map[uint32]uint32)
		}
		data.VertexRemaps[original] = index
	}
	angle := &data.Vertices[index]
	*angle = Nox_polygon_angle_data{Index: index, X: x, Y: y, Active: 1}
	data.NextVertex = max(data.NextVertex, index+1)
	return angle
}

func (t mapPolygonTable) nextVertex(index uint32) *Nox_polygon_angle_data {
	if t.state == nil {
		return nextMapPolygonVertex(index)
	}
	data := t.state.Table
	if data == nil {
		return nil
	}
	for ; index < data.NextVertex; index++ {
		if angle := &data.Vertices[index]; angle.Active != 0 {
			return angle
		}
	}
	return nil
}

func (t mapPolygonTable) vertexIndices(polygon *mapPolygonRecord, index uint32) []uint32 {
	if t.state != nil {
		return t.state.Table.VertexIndices[index]
	}
	if data := mapPolygonVertices(unsafe.Pointer(polygon)); data != nil {
		return unsafe.Slice(data, polygon.VertexCount)
	}
	return nil
}

func (t mapPolygonTable) scriptNames(polygon *mapPolygonRecord, index uint32) *mapPolygonScriptNames {
	if t.state != nil {
		return t.state.Table.ScriptNames[index]
	}
	return mapPolygonScript(unsafe.Pointer(polygon))
}
