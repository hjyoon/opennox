package legacy

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func readEmptyWallTestDefinitions(t *testing.T, srv *server.Server, count int) {
	t.Helper()
	if count == 0 {
		return
	}
	// The definition has a 40-byte aligned header and one padded empty
	// sprite count per direction. Rewind so every tag starts at offset zero.
	size := 40 + 8*int(server.WallDirLeftHalfArrowUp-server.WallDirUp+1)
	data, _ := alloc.Make([]byte{}, size+4)
	binary.LittleEndian.PutUint32(data[size:], 0x454e4420)
	file := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
	defer file.Free()
	for i := 0; i < count; i++ {
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		if err := srv.Walls.ReadWall(file); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMapgenWallDefinitionSlotsAgainstGAMEEXE(t *testing.T) {
	data, err := os.ReadFile("testdata/mapgen_wall_definition_slots_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []struct {
		Method        string
		Index, Loaded int
		Period, Limit byte
		Existing      bool
		Grid          [2]int
		Before, After [8]byte
		Result        int32
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 15 {
		t.Fatalf("original wall placement and rebuild cases = %d, want 15", len(samples))
	}

	InitBlobData()
	preserveMapgenWorkspaceSettings(t)
	world := newMapgenTestWallGrid(t)
	brush := mapgenWallBrush_97CB84()
	oldHead := mapStaging.wallHead
	t.Cleanup(func() { mapStaging.wallHead = oldHead })
	for _, sample := range samples {
		t.Run(fmt.Sprintf("%s/row_%d_loaded_%d", sample.Method, sample.Index, sample.Loaded), func(t *testing.T) {
			world.Walls.Reset()
			world.Walls.ResetDefs()
			readEmptyWallTestDefinitions(t, world, sample.Loaded)
			if got := len(world.Walls.Defs()); got != sample.Loaded {
				t.Fatalf("loaded %d definitions, want %d", got, sample.Loaded)
			}
			definition := world.Walls.DefinitionSlot_410D40(sample.Index)
			definition.VariationPeriod = sample.Period
			definition.VariationCounts[0][0] = sample.Limit
			brush.TileIndex, brush.Direction, brush.Variation = uint32(sample.Index), 0, 11
			mapgenTileState_97CB60().MergeWalls, mapgenTileState_97CB60().RepeatWalls = 0, 1
			grid := image.Pt(sample.Grid[0], sample.Grid[1])
			if sample.Existing {
				w := world.Walls.CreateAtGrid(grid)
				w.Direction, w.TileIndex, w.Variation, w.SightSegments = sample.Before[0], sample.Before[1], sample.Before[2], sample.Before[3]
				w.WallFlags, w.Health = wall.Flags(sample.Before[4]), sample.Before[7]
			}
			var result int32
			switch sample.Method {
			case "staged":
				source := server.Wall{TileIndex: byte(sample.Index), Variation: 4, GridX: 13, GridY: 13, Health: 39}
				mapStaging.wallHead = &mapStagedWall{Wall: &source}
				result = placeMapgenStagedWalls(23, 23, nil)
			case "brush":
				point := mapgenWaypointPoint{}
				result = int32(placeMapgenWall_526E60(&point.x, nil))
			case "rebuild":
				if sample.Existing {
					brush.TileIndex = uint32((sample.Index + 1) % 80)
				}
				access := mapgenWallRebuildProductionAccess(nil, &brush.TileIndex)
				access.floorLayers = func(int32, int32) (int32, int32) { return emptyFloorPaintIndex, emptyFloorPaintIndex }
				access.direction = func(int) uint32 { return 0 }
				access.create = func(at image.Point) *server.Wall {
					// Only the cell used for the comparison has a free wall.
					if at == grid {
						return world.Walls.CreateAtGrid(at)
					}
					return nil
				}
				result = rebuildMapgenWallRegion_527450(15, 15, access)
			default:
				t.Fatalf("unexpected original method %q", sample.Method)
			}
			w := world.Walls.GetWallAtGrid(grid)
			if w == nil {
				t.Fatalf("no wall at %v; result %d, want %d", grid, result, sample.Result)
			}
			got := [8]byte{w.Direction, w.TileIndex, w.Variation, w.SightSegments, byte(w.WallFlags), w.GridX, w.GridY, w.Health}
			if result != sample.Result || got != sample.After {
				t.Errorf("wall bytes %v, result %d, want %v and %d", got, result, sample.After, sample.Result)
			}
		})
	}
}

func TestMapgenWallPlacementRejectsTileOutsideFixedTable(t *testing.T) {
	InitBlobData()
	preserveMapgenWorkspaceSettings(t)
	world := newMapgenTestWallGrid(t)
	oldHead := mapStaging.wallHead
	t.Cleanup(func() { mapStaging.wallHead = oldHead })
	const invalid = 80
	brush := mapgenWallBrush_97CB84()
	brush.TileIndex = invalid
	point := mapgenWaypointPoint{}
	if result := placeMapgenWall_526E60(&point.x, nil); result != 0 || world.Walls.GetWallAtGrid(image.Pt(128, 128)) != nil {
		t.Fatalf("invalid brush created a wall, result %d", result)
	}
	staged := &server.Wall{GridX: 12, GridY: 12, TileIndex: invalid}
	mapStaging.wallHead = &mapStagedWall{Wall: staged}
	if result := placeMapgenStagedWalls(23, 23, nil); result != 0 || world.Walls.GetWallAtGrid(image.Pt(13, 13)) != nil {
		t.Fatalf("invalid staged tile created a wall, result %d", result)
	}
}
