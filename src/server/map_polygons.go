package server

const (
	MapPolygonCapacity       = 255
	MapPolygonVertexCapacity = 1024
)

// MapPolygonRecord preserves the 140-byte layout at GAME.EXE 0065B2B8.
type MapPolygonRecord struct {
	DataMarker     uint32 // PE32 +0x00. The legacy ABI stores the script data pointer here.
	Name           [76]byte
	Index          uint32 // PE32 +0x50.
	Active         uint32 // PE32 +0x54.
	Bounds         [4]int32
	Color          [3]byte
	_              byte
	VertexMarker   uint32 // PE32 +0x6C. The legacy ABI stores the vertex pointer here.
	Handlers       [2]ScriptCallback
	VertexCount    uint16
	AudioZone      byte
	_              byte
	Flags          uint32
	VisitedPlayers uint32
}

// MapPolygonVertex preserves the 16-byte layout at GAME.EXE 006572B8.
type MapPolygonVertex struct {
	Index  uint32
	X      float32
	Y      float32
	Active uint32
}

type MapPolygonScriptNames [2]MapScriptCallbackName

// MapPolygonTable keeps polygon pointers stable for the lifetime of a world.
// Vertex indices and script names are owned by the polygon's table slot.
type MapPolygonTable struct {
	Records       [MapPolygonCapacity]MapPolygonRecord
	Vertices      [MapPolygonVertexCapacity]MapPolygonVertex
	VertexIndices [MapPolygonCapacity][]uint32
	ScriptNames   [MapPolygonCapacity]*MapPolygonScriptNames
	VertexRemaps  map[uint32]uint32
	NextPolygon   uint32
	NextVertex    uint32
}

type MapPolygonState struct {
	Table                    *MapPolygonTable
	RaySequence              uint32
	QuestRegionCount         int32
	PreviousQuestRegionCount int32
}

func (s *MapPolygonState) EnsureTable() *MapPolygonTable {
	if s.Table == nil {
		s.Table = &MapPolygonTable{NextPolygon: 1, NextVertex: 1}
		for i := range s.Table.Records {
			s.Table.Records[i].Handlers[0].Func = -1
			s.Table.Records[i].Handlers[1].Func = -1
		}
	}
	return s.Table
}
