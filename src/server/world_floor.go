package server

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const FloorGridSize = 128
const FloorSubtileBatchSize = 10 // GAME.EXE 00422169 allocates ten 20-byte PE32 nodes.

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

// FloorSubtileFreeList is a single head pointer for the list at GAME.EXE
// 00663EC8. The caller owns the batches behind the list.
type FloorSubtileFreeList struct {
	Head *FloorSubtile
}

func (list *FloorSubtileFreeList) Take(fields FloorTileFields, allocate func() *[FloorSubtileBatchSize]FloorSubtile) *FloorSubtile {
	if list.Head == nil {
		batch := allocate()
		if batch == nil {
			return nil
		}
		for i := 1; i < len(batch); i++ {
			batch[i-1].Next = &batch[i]
		}
		batch[len(batch)-1].Next = nil
		list.Head = &batch[0]
	}
	node := list.Head
	list.Head = node.Next
	*node = FloorSubtile{FloorTileFields: fields}
	return node
}

func (list *FloorSubtileFreeList) Put(node *FloorSubtile) {
	node.Next = list.Head
	list.Head = node
}

func (list *FloorSubtileFreeList) PutList(head **FloorSubtile) {
	for node := *head; node != nil; {
		next := node.Next
		list.Put(node)
		node = next
	}
	*head = nil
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
	columns        [][]FloorCell
	freeSubtiles   FloorSubtileFreeList
	subtileBatches []*[FloorSubtileBatchSize]FloorSubtile
}

// Init creates the zeroed 128 by 128 grid allocated at GAME.EXE 00410F60.
// Columns are contiguous and indexed by the first coordinate.
func (f *worldFloor) Init() {
	f.Free()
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

func (f *worldFloor) SubtileFreeList() *FloorSubtileFreeList {
	return &f.freeSubtiles
}

func (f *worldFloor) NewSubtile(fields FloorTileFields) *FloorSubtile {
	return f.freeSubtiles.Take(fields, func() *[FloorSubtileBatchSize]FloorSubtile {
		// The optional native draw callback can read the entire linked list.
		batch := (*[FloorSubtileBatchSize]FloorSubtile)(alloc.CallocC(FloorSubtileBatchSize, unsafe.Sizeof(FloorSubtile{})))
		if batch != nil {
			f.subtileBatches = append(f.subtileBatches, batch)
		}
		return batch
	})
}

// Free discards the grid and releases the batches owned by this floor.
func (f *worldFloor) Free() {
	for _, batch := range f.subtileBatches {
		alloc.Free(batch)
	}
	*f = worldFloor{}
}
