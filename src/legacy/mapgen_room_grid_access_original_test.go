package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

type mapgenRoomGridOriginalChange struct {
	Lookup int
	Field  string
	Value  int32
}

type mapgenRoomGridOriginalCase struct {
	Name, Operation       string
	Width, Height         int32
	Position              [2]uint32
	Seeds, Owners         [][4]int32
	Changes               []mapgenRoomGridOriginalChange
	StartPlane, Plane     int32
	LiveWidth, LiveHeight int32
	Result                int32
	Steps                 [][3]int32
}

func TestMapgenRoomGridAccessAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00521100, 00521180, and 00521200 used two real PE32
	// row tables. The fixture changed the active grid before selected 00520E60 calls.
	data, err := os.ReadFile("testdata/mapgen_room_grid_access_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []mapgenRoomGridOriginalCase
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 42 {
		t.Fatal("expected 42 GAME.EXE room operations")
	}
	totalLookups := 0
	for _, sample := range samples {
		totalLookups += len(sample.Steps)
		t.Run(sample.Name, func(t *testing.T) {
			saved := legacyMapgenLayout.grid
			defer func() { legacyMapgenLayout.grid = saved }()
			var arrays [2][7][7]mapgenGridCell
			var rowPointers [2][7]*mapgenGridCell
			var planes [2]mapgenGridView
			for plane, side := range [2]int{7, 5} {
				half := int32(side / 2)
				for x := 0; x < side; x++ {
					rowPointers[plane][x] = &arrays[plane][x][0]
					for y := 0; y < side; y++ {
						arrays[plane][x][y] = mapgenGridCell{x: int32(x) - half, y: int32(y) - half}
					}
				}
				planes[plane] = mapgenGridView{rows: rowPointers[plane][:side], offset: half}
			}
			for _, seed := range sample.Seeds {
				plane, x, y, owner := seed[0], seed[1], seed[2], seed[3]
				planes[plane].at(x, y).room = uint32(owner)
			}
			room := mapgenRoomGeometry{
				cellDimensions: [2]mapgenDimension{mapgenDimension(sample.Width), mapgenDimension(sample.Height)},
				position:       [2]legacyUint32{legacyUint32(sample.Position[0]), legacyUint32(sample.Position[1])},
			}
			active := sample.StartPlane
			legacyMapgenLayout.grid = mapgenGridStorage{mapgenGridView: planes[active]}
			var steps [][3]int32
			at := func(x, y int32) *mapgenGridCell {
				ordinal := len(steps) + 1
				for _, change := range sample.Changes {
					if change.Lookup != ordinal {
						continue
					}
					switch change.Field {
					case "plane":
						active = change.Value
						legacyMapgenLayout.grid.mapgenGridView = planes[active]
					case "width":
						room.cellDimensions[0] = mapgenDimension(change.Value)
					case "height":
						room.cellDimensions[1] = mapgenDimension(change.Value)
					default:
						t.Fatalf("unknown change field %q", change.Field)
					}
				}
				steps = append(steps, [3]int32{x, y, active})
				return mapgenGridCellAt_520E60(x, y)
			}
			var result int32
			switch sample.Operation {
			case "stamp":
				result = mapgenSetRoomCells(&room, 1, at)
			case "vacate":
				result = mapgenSetRoomCells(&room, 0, at)
			case "find":
				result = int32(mapgenFindRoomOccupant(&room, at))
			default:
				t.Fatalf("unknown room operation %q", sample.Operation)
			}
			if result != sample.Result || active != sample.Plane ||
				int32(room.cellDimensions[0]) != sample.LiveWidth || int32(room.cellDimensions[1]) != sample.LiveHeight {
				t.Errorf("result/plane/dimensions=%d/%d/%v, want %d/%d/%v", result, active, room.cellDimensions,
					sample.Result, sample.Plane, [2]int32{sample.LiveWidth, sample.LiveHeight})
			}
			if !slices.Equal(steps, sample.Steps) {
				t.Errorf("lookups=%v, want %v", steps, sample.Steps)
			}
			var owners [][4]int32
			for plane, view := range planes {
				for x, row := range view.rows {
					for y := range view.rows {
						cell := arrays[plane][x][y]
						if cell.x != int32(x)-view.offset || cell.y != int32(y)-view.offset {
							t.Error("room grid coordinate words changed")
						}
						if cell.room != 0 {
							owners = append(owners, [4]int32{int32(plane), cell.x, cell.y, int32(cell.room)})
						}
					}
					if row != &arrays[plane][x][0] {
						t.Error("room grid row pointer changed")
					}
				}
			}
			if !slices.Equal(owners, sample.Owners) {
				t.Errorf("owners=%v, want %v", owners, sample.Owners)
			}
		})
	}
	if totalLookups != 220 {
		t.Errorf("total lookups=%d,want 220", totalLookups)
	}
}
