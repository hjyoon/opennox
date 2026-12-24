package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenFloorEditorKeepsSelectedTilesInTheirWorld(t *testing.T) {
	state := snapshotMapgenTileState_4D3C70()
	cache := floorCache
	t.Cleanup(func() {
		restoreMapgenTileState_4D3C50(&state)
		floorCache = cache
	})
	newWorld := func(name string, index int) *server.Server {
		world := new(server.Server)
		world.Floor.Init()
		t.Cleanup(world.Floor.Free)
		for _, i := range []int{7, 23} {
			tile := &world.FloorTiles.Definitions[i]
			tile.VariantColumns, tile.VariantRows = 3, 3
		}
		copy(world.FloorTiles.Definitions[index].NameBuf[:], name)
		return world
	}
	first, second := newWorld("FirstFloor", 7), newWorld("SecondFloor", 23)
	mapgenFloorEditorInWorld(first).setVariantMode_51D5C0(1)
	mapgenFloorEditorInWorld(second).setVariantMode_51D5C0(1)
	if selectMapgenTileByNameInWorld_51D4D0(first, alloc.InternCString("FirstFloor")) != 1 ||
		selectMapgenTileVariantInWorld_51D570(first, 2) != 1 ||
		selectMapgenTileByNameInWorld_51D4D0(second, alloc.InternCString("SecondFloor")) != 1 ||
		selectMapgenTileVariantInWorld_51D570(second, 3) != 1 {
		t.Fatal("could not prepare the distinct floor brushes")
	}
	for _, sample := range []struct {
		world          *server.Server
		index, variant int32
	}{{first, 7, 2}, {second, 23, 3}} {
		mapgenFloorEditorInWorld(sample.world).paintTile(&mapgenWorldPoint{x: 113, y: 121})
		layer := sample.world.Floor.Columns()[2][2].Lower
		if layer.TileIndex != sample.index || layer.TileVariant != sample.variant {
			t.Errorf("painted tile and variant %d/%d, want %d/%d", layer.TileIndex, layer.TileVariant, sample.index, sample.variant)
		}
	}
	if snapshotMapgenTileState_4D3C70() != state {
		t.Fatal("world paint changed the legacy brush")
	}
}

func TestGeneratedFloorFillAndFloodUseTheRequestedWorld(t *testing.T) {
	oldServer, oldCache := GetServer, floorCache
	oldState := snapshotMapgenTileState_4D3C70()
	oldEdgeActive := floorEditorState.edgeSelectionActive_8341F0
	oldCount, oldOverflow := floorEditorState.floodCount, *floorFloodOverflow()
	floorEditorState.floodCount, *floorFloodOverflow() = 17, 1
	t.Cleanup(func() {
		GetServer, floorCache = oldServer, oldCache
		restoreMapgenTileState_4D3C50(&oldState)
		floorEditorState.edgeSelectionActive_8341F0 = oldEdgeActive
		floorEditorState.floodCount, *floorFloodOverflow() = oldCount, oldOverflow
	})
	first, second := new(server.Server), new(server.Server)
	for _, world := range []*server.Server{first, second} {
		world.Floor.Init()
		t.Cleanup(world.Floor.Free)
	}
	GetServer = func() Server { return waypointSectionReadTestServer506260{world: second} }
	tile := &first.FloorTiles.Definitions[7]
	copy(tile.NameBuf[:], "FirstFloor")
	tile.VariantColumns, tile.VariantRows = 3, 3
	first.FloorEdges.Count = 3
	edge := &first.FloorEdges.Definitions[2]
	copy(edge.Name[:], "FirstEdge")
	edge.VariantExtentX, edge.VariantExtentY = 3, 3

	var fill mapgenDecorFill
	for i, ch := range "FirstFloor" {
		fill.tile_name[i] = mapgenDecorChar(ch)
	}
	for i, ch := range "FirstEdge" {
		fill.object_name[i] = mapgenDecorChar(ch)
	}
	worldCenter := mapgenWorldPoint{x: 113, y: 121}
	var origin mapgenWorldPoint
	mapgenInvertWorldCoords_4D3E30(&worldCenter, &origin)
	origin.x -= mapgenCellSize / 2
	origin.y -= mapgenCellSize / 2
	if got := mapgenPlaceFloorFill(&fill, mapgenFloorFillArea{origin: origin, width: 1, height: 1}, mapgenFloorRectangle, first); got != 1 {
		t.Fatalf("room floor fill returned %d, want 1", got)
	}
	cell := &first.Floor.Columns()[2][2]
	if cell.Lower.TileIndex != 7 || cell.UpperEdges == nil || cell.UpperEdges.TileIndex != 7 || cell.UpperEdges.EdgeIndex != 2 {
		t.Fatalf("selected floor and edge did not reach the target world: tile %d, edge %+v", cell.Lower.TileIndex, cell.UpperEdges)
	}
	other := &second.Floor.Columns()[2][2]
	if other.Lower.TileIndex != 0 || other.UpperEdges != nil || floorEditorState.edgeSelectionActive_8341F0 != oldEdgeActive ||
		floorEditorState.floodCount != 17 || *floorFloodOverflow() != 1 || snapshotMapgenTileState_4D3C70() != oldState {
		t.Fatal("room floor fill changed the active world or legacy editor")
	}
}

func TestStagedFloorRestoresBrushButKeepsEdgeSelection(t *testing.T) {
	world := new(server.Server)
	workspace := &world.MapgenWorkspace
	workspace.FloorBrush = server.MapgenFloorBrushState{SelectedTile: 7, SelectedVariant: 4, BrushMode: 2, EdgeTile: 255}
	firstBrush := workspace.FloorBrush
	edgeDef := &world.FloorEdges.Definitions[0]
	edgeDef.VariantCount = [2]byte{1}
	world.FloorEdges.Count = 1
	world.FloorTiles.Definitions[0].VariantColumns, world.FloorTiles.Definitions[0].VariantRows = 3, 3
	world.MapgenStaging.Tiles = &server.StagedFloorTile{X: -1200, Y: -1600, Layer: &server.StagedFloorLayer{
		Subtiles: &server.FloorSubtile{FloorTileFields: server.FloorTileFields{TileIndex: 0, TileVariant: 2, EdgeIndex: 0}},
	}}
	if placeMapgenStagedTiles(0, 0, world) != 1 || workspace.FloorBrush != firstBrush || workspace.FloorEdgeSelectionActive != 1 {
		t.Fatalf("restored brush %+v with edge selection %d", workspace.FloorBrush, workspace.FloorEdgeSelectionActive)
	}
}
