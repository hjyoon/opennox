package legacy

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestMapgenFloorBrushGridAgainstGameEXE(t *testing.T) {
	// The fixture captures the grid arguments at 0051D9C0 and the selected
	// quarter at 0051DA70. The flood coordinates come from the registers at
	// 0054384D, before the original begins visiting cells.
	data, err := os.ReadFile("testdata/floor_brush_grid_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		Brush []struct {
			Name                              string
			Position                          [2]uint32
			Tile                              uint32
			Grid                              [4]int32
			Brush                             *[8]int64
			Placed                            *[3]int32
			Control                           uint16
			InitialMode, BrushMode, ModeAfter uint32
			Result                            int32
		}
		Flood []struct {
			Position [2]int32
			Grid     [4]int32
			Control  uint16
		}
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if len(original.Brush) != 114 || len(original.Flood) != 12 {
		t.Fatalf("original brush/flood case counts = %d/%d, want 114/12", len(original.Brush), len(original.Flood))
	}
	selected := memmap.PtrUint32(mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
	variant := memmap.PtrUint32(mapgenTileStateBase, 0x97CB68-mapgenTileStateBase)
	oldTile, oldVariant := *selected, *variant
	mode, edge, edgeVariation := mapgenTileState_97CB60().BrushMode, mapgenTileState_97CB60().EdgeTile, mapgenTileState_97CB60().EdgeVariation
	t.Cleanup(func() {
		*selected, *variant = oldTile, oldVariant
		mapgenTileState_97CB60().BrushMode, mapgenTileState_97CB60().EdgeTile, mapgenTileState_97CB60().EdgeVariation = mode, edge, edgeVariation
	})
	for i, sample := range original.Brush {
		t.Run(fmt.Sprintf("%03d-%s", i, sample.Name), func(t *testing.T) {
			if sample.Control != 0x0e3f {
				t.Fatalf("x87 control word = %04x", sample.Control)
			}
			*selected, *variant = sample.Tile, 3
			mapgenTileState_97CB60().BrushMode, mapgenTileState_97CB60().EdgeTile, mapgenTileState_97CB60().EdgeVariation = sample.InitialMode, 9, 5
			input := mapgenWorldPoint{x: math.Float32frombits(sample.Position[0]), y: math.Float32frombits(sample.Position[1])}
			visits, paints := 0, 0
			place := func(x, y, dx, dy int32, brush *mapgenFloorBrush) int32 {
				visits++
				if got := [4]int32{x, y, dx, dy}; got != sample.Grid || mapgenTileState_97CB60().BrushMode != sample.BrushMode {
					t.Errorf("grid/mode = %v/%d, want %v/%d", got, mapgenTileState_97CB60().BrushMode, sample.Grid, sample.BrushMode)
				}
				if (brush == nil) != (sample.Brush == nil) {
					t.Fatalf("brush = %v, want %v", brush, sample.Brush)
				}
				if brush != nil {
					got := [8]int64{int64(brush.tileID), int64(brush.tileVariant), int64(brush.anchorMode),
						int64(brush.anchorX), int64(brush.anchorY), int64(brush.anchorLayer), int64(brush.edgeID), int64(brush.edgeVariant)}
					if got != *sample.Brush {
						t.Errorf("brush = %v, want %v", got, *sample.Brush)
					}
				}
				return applyMapgenTileQuarter_51D9C0(x, y, dx, dy, brush, func(col, row int32, _ *mapgenFloorBrush, layer int32) int32 {
					paints++
					if got := [3]int32{col, row, layer}; sample.Placed == nil || got != *sample.Placed {
						t.Errorf("painted quarter = %v, want %v", got, sample.Placed)
					}
					return 73
				})
			}
			var result int32
			switch sample.Name {
			case "tile":
				result = readMapgenTileCoordinate_51D8F0(&input, sample.Tile, 3, place)
			case "subtile":
				point := mapgenWaypointPoint{x: mapgenDecorFloat(input.x), y: mapgenDecorFloat(input.y)}
				result = paintMapgenSubtile_544310(&point, place)
			default:
				t.Fatalf("unexpected original brush operation %q", sample.Name)
			}
			wantPaints := 1
			if sample.Placed == nil {
				wantPaints = 0
			}
			if visits != 1 || paints != wantPaints || result != sample.Result || mapgenTileState_97CB60().BrushMode != sample.ModeAfter {
				t.Errorf("visits/paints/result/mode = %d/%d/%d/%d, want 1/%d/%d/%d",
					visits, paints, result, mapgenTileState_97CB60().BrushMode, wantPaints, sample.Result, sample.ModeAfter)
			}
		})
	}
	for i, sample := range original.Flood {
		t.Run(fmt.Sprintf("flood-%02d", i), func(t *testing.T) {
			if sample.Control != 0x0e3f {
				t.Fatalf("x87 control word = %04x", sample.Control)
			}
			x, y, dx, dy := mapgenTileGridPosition(float64(sample.Position[0]), float64(sample.Position[1]))
			if got := [4]int32{x, y, dx, dy}; got != sample.Grid {
				t.Errorf("grid at %v = %v, want %v", sample.Position, got, sample.Grid)
			}
		})
	}
}
