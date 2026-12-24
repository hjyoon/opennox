package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestFloorBrushRecyclesSubtilesInTheirWorld_51DA70(t *testing.T) {
	oldCacheValid := floorCache.valid
	t.Cleanup(func() {
		floorCache.valid = oldCacheValid
	})
	brush := &mapgenFloorBrush{tileID: 9, edgeID: 2, edgeVariant: 3}
	buildWorld := func(t *testing.T) (*server.Server, *server.FloorCell) {
		t.Helper()
		world := new(server.Server)
		world.Floor.Init()
		t.Cleanup(world.Floor.Free)
		definition := &world.FloorTiles.Definitions[brush.tileID]
		definition.VariantColumns, definition.VariantRows = 3, 3
		cell := &world.Floor.Columns()[2][2]
		cell.LayerFlags, cell.Lower.TileIndex = floorMapLowerLayer, 7
		return world, cell
	}
	paint := func(t *testing.T, world *server.Server, cell *server.FloorCell) *server.FloorSubtile {
		t.Helper()
		editor := mapgenFloorEditorInWorld(world)
		editor.brush.BrushMode, editor.brush.VariantMode, editor.brush.SelectedVariant = 1, 1, 2
		want := server.FloorTileFields{TileIndex: 9, TileVariant: 2, EdgeIndex: 2, EdgeVariant: 3}
		if editor.applyBrush_51DA70(2, 2, brush, floorMapLowerLayer, 0) != 1 ||
			cell.LowerEdges == nil || cell.LowerEdges.FloorTileFields != want || cell.LowerEdges.Next != nil {
			t.Fatal("brush did not paint the expected subtile")
		}
		return cell.LowerEdges
	}
	for _, tc := range []struct {
		name string
		mode uint32
	}{
		{name: "erase a subtile", mode: 1},
		{name: "erase the painted layer", mode: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first, firstCell := buildWorld(t)
			second, secondCell := buildWorld(t)
			node := paint(t, first, firstCell)
			editor := mapgenFloorEditorInWorld(first)
			editor.brush.BrushMode = tc.mode
			if editor.applyBrush_51DA70(2, 2, nil, floorMapLowerLayer, 0) != 1 || firstCell.LowerEdges != nil {
				t.Fatal("eraser did not return the subtile")
			}
			if paint(t, second, secondCell) == node {
				t.Fatal("another world's brush reused the erased subtile")
			}
			firstCell.LayerFlags, firstCell.Lower.TileIndex = floorMapLowerLayer, 7
			if paint(t, first, firstCell) != node {
				t.Fatal("the original world did not reuse the erased node")
			}
		})
	}
}
