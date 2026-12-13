//go:build cgo

package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
)

func TestFloorFloodNativeCABI(t *testing.T) {
	const columns, rows, tile, edgeID = 12, 14, 7, 9
	grid, freeGrid := alloc.Make([]worldTileCell411160(nil), columns*rows)
	t.Cleanup(freeGrid)
	owners, freeOwners := alloc.Make([]unsafe.Pointer(nil), columns)
	t.Cleanup(freeOwners)
	nodes, freeNodes := alloc.Make([]tileListNativeNode411350(nil), 10)
	t.Cleanup(freeNodes)
	for i := range nodes[:len(nodes)-1] {
		nodes[i].Next = &nodes[i+1]
	}
	for x := range owners {
		owners[x] = unsafe.Pointer(&grid[x*rows])
	}
	at := func(x, y int) *worldTileCell411160 { return &grid[x*rows+y] }
	for i := range grid {
		grid[i].UpperTileIndex, grid[i].LowerTileIndex = tile, tile
	}

	owner := (*unsafe.Pointer)(worldTileHeadCell411160())
	pool, floorMode := cfixture.Game4TilesBrushState()
	count := cfixture.Game4TilesWorklistCount()
	scratch := memmap.Slice(0x973F18, 16200)[:6004]
	saved := [6004]byte(scratch)
	mode, selectedTile := memmap.PtrUint32(0x973F18, 35916), memmap.PtrUint32(0x973F18, 35912)
	_, edge, variation := cfixture.Game4TilesEdgeWords()
	oldOwner, oldPool := *owner, *pool
	oldCount, oldFloorMode, oldMode, oldTile := *count, *floorMode, *mode, *selectedTile
	oldEdge, oldVariation := *edge, *variation
	t.Cleanup(func() {
		*owner, *pool = oldOwner, oldPool
		*count, *floorMode, *mode, *selectedTile = oldCount, oldFloorMode, oldMode, oldTile
		*edge, *variation = oldEdge, oldVariation
		copy(scratch, saved[:])
	})
	*owner, *pool = unsafe.Pointer(&owners[0]), unsafe.Pointer(&nodes[0])
	*floorMode, *mode, *selectedTile, *edge, *variation = 1, 0, tile, edgeID, 2
	clear(scratch)
	*count = 500
	cfixture.Game4TilesEnqueue(9, 11, 1, tile)
	if *count != 500 || !floorFloodTestOverflow() {
		t.Fatal("worklist cap did not report overflow")
	}
	*count = 0
	cfixture.Game4TilesEnqueue(9, 11, 1, tile)
	cfixture.Game4TilesEnqueue(9, 11, 1, tile)
	cfixture.Game4TilesEnqueue(9, 10, 3, tile)
	cfixture.Game4TilesEnqueue(9, 1, 1, tile)
	cfixture.Game4TilesEnqueue(1, 11, 2, tile)
	if *count != 2 {
		t.Fatalf("deduplication or border filtering left %d entries", *count)
	}
	out := [3]uint32{}
	if cfixture.Game4TilesDequeue(&out) != 1 || out != [3]uint32{9, 10, 3} || *count != 1 {
		t.Fatalf("first native pop = %v, count = %d", out, *count)
	}
	if cfixture.Game4TilesDequeue(&out) != 1 || out != [3]uint32{9, 11, 1} || *count != 0 {
		t.Fatalf("second native pop = %v, count = %d", out, *count)
	}
	if cfixture.Game4TilesDequeue(&out) != 0 || out != [3]uint32{9, 11, 1} {
		t.Fatalf("empty native pop wrote %v", out)
	}

	def := &worldTileDefinitions411160()[tile]
	oldWidth, oldHeight := def.VariantColumns, def.VariantRows
	t.Cleanup(func() { def.VariantColumns, def.VariantRows = oldWidth, oldHeight })
	def.VariantColumns, def.VariantRows = 2, 3
	dims := thingEdgeBytes411850(edgeID, 28696, 2)
	oldDims := [2]byte(dims)
	t.Cleanup(func() { copy(dims, oldDims[:]) })
	dims[0], dims[1] = 3, 3

	// This seed belongs to the left quarter at (9, 11). The adjacent tiles
	// have another base tile and receive the boundary subtiles in native order.
	at(9, 11).UpperTileIndex = 5
	brush := mapgenFloorBrush{tileID: tile, edgeID: edgeID}
	status := game4TilesTestApplyFlood(&[2]int32{449, 495}, &brush)
	first := at(10, 11).LowerEdges
	if status != 1 || *count != 0 || floorFloodTestOverflow() || brush.edgeVariation != 7 || first != &nodes[0] {
		t.Fatalf("flood status = %d, count = %d, edge variation = %d", status, *count, brush.edgeVariation)
	}
	for i, want := range []struct {
		node *tileListNativeNode411350
		kind int32
	}{
		{first, 4}, {at(10, 10).LowerEdges, 1}, {at(9, 11).LowerEdges, 6}, {at(9, 10).LowerEdges, 3},
		{at(9, 10).UpperEdges, 0}, {at(10, 11).UpperEdges, 2}, {at(8, 11).UpperEdges, 5}, {at(9, 12).UpperEdges, 7},
	} {
		node := &nodes[i]
		if node != want.node || node.TileIndex != tile || node.EdgeIndex != edgeID || node.EdgeVariant != want.kind || node.Next != nil {
			t.Fatalf("flood emission %d = %+v at %p, want edge variation %d at %p", i, node, node, want.kind, want.node)
		}
	}
	if cfixture.Game4TilesApplySubtile(448.5, 494.5) != 1 || *floorMode != 0 || at(9, 11).UpperEdges == nil {
		t.Fatal("native subtile producer did not paint the selected quarter and reset the mode")
	}
	*selectedTile = 255
	if cfixture.Game4TilesApplySubtile(448.5, 494.5) != 1 || *floorMode != 0 || at(9, 11).UpperEdges != nil {
		t.Fatal("native no-tile sentinel did not clear the quarter and reset the mode")
	}
}

func floorFloodTestOverflow() bool { return memmap.Uint32(0x973F18, 22200) != 0 }
