package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestFloorEdgeVariantUsesItsWorld_5440A0(t *testing.T) {
	state := snapshotMapgenTileState_4D3C70()
	oldSelection := floorEditorState.edgeSelectionActive_8341F0
	t.Cleanup(func() {
		restoreMapgenTileState_4D3C50(&state)
		floorEditorState.edgeSelectionActive_8341F0 = oldSelection
	})

	first, second := new(server.Server), new(server.Server)
	first.FloorEdges.Count, second.FloorEdges.Count = 1, 1
	firstEdge, secondEdge := &first.FloorEdges.Definitions[0], &second.FloorEdges.Definitions[0]
	copy(firstEdge.Name[:], "WoodEdge")
	copy(secondEdge.Name[:], "WaterEdge")
	firstEdge.VariantExtentX, firstEdge.VariantExtentY = 3, 3
	secondEdge.VariantExtentX, secondEdge.VariantExtentY = 5, 3

	wood := alloc.InternCString("WoodEdge")
	if findMapgenFloorEdge_543FB0(wood, first) != 0 || findMapgenFloorEdge_543FB0(wood, second) != -1 {
		t.Fatal("separate edge catalogs resolved the same name")
	}
	if selectMapgenFloorEdgeByName_544020(wood, first) != 1 {
		t.Fatal("the available edge was not selected")
	}
	random := func(minimum, maximum int32) int32 {
		t.Fatal("selector 5 should not draw a random number")
		return 0
	}
	if resolveMapgenFloorEdgeVariant(0, 5, random, first) != 5 ||
		resolveMapgenFloorEdgeVariant(0, 5, random, second) != 7 {
		t.Fatal("the edge brush did not use the selected world's extents")
	}

	// The original EDGE index 64 addresses the first FLOR row.
	firstTile, secondTile := &first.FloorTiles.Definitions[0], &second.FloorTiles.Definitions[0]
	firstTile.VariantCount, secondTile.VariantCount = 70, 64
	firstTile.VariantColumns, firstTile.VariantRows = 5, 3
	secondTile.VariantColumns, secondTile.VariantRows = 3, 3
	if selectMapgenFloorEdge_544070(0, second) != 1 || selectMapgenFloorEdgeVariant_5440A0(64, first) != 1 ||
		selectMapgenFloorEdgeVariant_5440A0(64, second) != 0 || first.MapgenWorkspace.FloorBrush.EdgeVariation != 64 ||
		second.MapgenWorkspace.FloorBrush.EdgeVariation != 0 || floorEditorState.edgeSelectionActive_8341F0 != oldSelection {
		t.Fatal("the original FLOR overlap did not use the world's variant count")
	}
	if floorEdgeSelectorInWorld_411490(first, 64, 3) != 1 || floorEdgeSelectorInWorld_411490(second, 64, 3) != 3 {
		t.Fatal("the original FLOR overlap did not use the world's extents")
	}
}
