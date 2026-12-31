package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestFloorTextureMissingDefinition_4117E0(t *testing.T) {
	if checkFloorTextureRequirement(nil) != 0 {
		t.Fatal("empty floor definition requested a texture")
	}
}

func TestFloorTileStateNativeLayout(t *testing.T) {
	var state floorTileState
	ptrWidth := unsafe.Sizeof(uintptr(0))
	stride := unsafe.Sizeof(server.TileDef{})
	if stride != 56+ptrWidth || unsafe.Offsetof(state.Definitions) != ptrWidth {
		t.Fatalf("floor definitions ABI: stride=%d offset=%d", stride, unsafe.Offsetof(state.Definitions))
	}
	if worldTileCapacity411160() != 128 || len(worldTileDefinitions411160()) != 176 {
		t.Fatal("floor grid or definition capacity changed")
	}
	if thingTileCountCell411540() != &floorTileStorage.Count || thingTileOwner411540(175) != &worldTileDefinitions411160()[175] {
		t.Fatal("terrain loader and renderer must share one native table")
	}
}

func TestResetMapFloorTiles4D14DDKeepsOriginalReleaseOrder(t *testing.T) {
	cells, freeCells := alloc.Make([]worldTileCell411160{}, worldTileCapacity*worldTileCapacity)
	t.Cleanup(freeCells)
	columns, freeColumns := alloc.Make([]*worldTileCell411160{}, worldTileCapacity)
	t.Cleanup(freeColumns)
	nodes, freeNodes := alloc.New([4]tileListNativeNode411350{})
	t.Cleanup(freeNodes)
	for x := range columns {
		columns[x] = &cells[x*worldTileCapacity]
	}
	priorRows, priorPool, priorValid := worldOwnerStorage.floorTileRows_85B7C0, floorEditorState.freeSubtiles_663EC8.Head, floorCache.valid
	t.Cleanup(func() {
		worldOwnerStorage.floorTileRows_85B7C0, floorEditorState.freeSubtiles_663EC8.Head, floorCache.valid = priorRows, priorPool, priorValid
	})
	worldOwnerStorage.floorTileRows_85B7C0 = unsafe.Pointer(unsafe.SliceData(columns))
	floorEditorState.freeSubtiles_663EC8.Head = &nodes[0]
	floorCache.valid = true
	grid := liveFloorMapGrid()
	first, last := grid.cell(1, 0), grid.cell(0, 1)
	first.LayerFlags, first.LowerEdges = 2, &nodes[1]
	last.LayerFlags, last.UpperEdges, last.LowerEdges = 3, &nodes[2], &nodes[3]
	last.Upper.EdgeVariant = 17

	ResetMapFloorTiles_4D14DD()
	if floorEditorState.freeSubtiles_663EC8.Head != &nodes[3] || nodes[3].Next != &nodes[2] ||
		nodes[2].Next != &nodes[1] || nodes[1].Next != &nodes[0] || nodes[0].Next != nil {
		t.Fatal("floor edges were not released in original row and layer order")
	}
	for _, cell := range []*worldTileCell411160{first, last} {
		if cell.LayerFlags != 0 || cell.Upper.TileIndex != 255 || cell.Lower.TileIndex != 255 || cell.UpperEdges != nil || cell.LowerEdges != nil {
			t.Fatalf("floor cell was not reset: %+v", cell)
		}
	}
	if floorCache.valid || last.Upper.EdgeVariant != 17 {
		t.Fatal("floor reset left the cache valid or replaced an untouched layer field")
	}
}
