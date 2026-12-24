package server

const FloorGridSize = 128

// FloorTileFields is the four-DWORD prefix shared by a floor layer and an edge.
type FloorTileFields struct {
	TileIndex   int32 // PE32 +0x00.
	TileVariant int32 // PE32 +0x04.
	EdgeIndex   int32 // PE32 +0x08.
	EdgeVariant int32 // PE32 +0x0C.
}

type FloorSubtile struct {
	FloorTileFields
	Next *FloorSubtile // PE32 +0x10.
}

// FloorCell stores the two triangles addressed by GAME.EXE 00411160.
type FloorCell struct {
	LayerFlags, Reserved byte            // PE32 +0x00 and +0x01.
	ReservedWord         uint16          // PE32 +0x02.
	Upper                FloorTileFields // PE32 +0x04.
	UpperEdges           *FloorSubtile   // PE32 +0x14.
	Lower                FloorTileFields // PE32 +0x18.
	LowerEdges           *FloorSubtile   // PE32 +0x28.
}

type worldFloor struct {
	columns [][]FloorCell
}

// Init creates the zeroed 128 by 128 grid allocated at GAME.EXE 00410F60.
// Columns are contiguous and indexed by the first coordinate.
func (f *worldFloor) Init() {
	cells := make([]FloorCell, FloorGridSize*FloorGridSize)
	f.columns = make([][]FloorCell, FloorGridSize)
	for column := range f.columns {
		start, end := column*FloorGridSize, (column+1)*FloorGridSize
		f.columns[column] = cells[start:end:end]
	}
}

func (f *worldFloor) Columns() [][]FloorCell {
	return f.columns
}

// Free drops the grid after its attached edge lists have been returned.
func (f *worldFloor) Free() {
	f.columns = nil
}
