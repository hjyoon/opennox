package legacy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestMapgenFloorFloodTraversalAgainstGameEXE(t *testing.T) {
	// GAME.EXE 005437E0 ran its actual worklist operations. The fixture reads
	// the complete worklist before the first pop and observes each 00543BC0
	// paint request without applying the brush.
	data, err := os.ReadFile("testdata/floor_flood_traversal_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type trace struct {
		Count  int
		SHA256 string
	}
	var cases []struct {
		Name        string
		Position    [2]int32
		Step        int32
		DefaultTile int32
		Overrides   [][4]int32
		Control     uint16
		Worklist    trace
		Paint       trace
		Overflow    uint32
		Result      int32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 8 {
		t.Fatalf("original floor flood cases = %d, want 8", len(cases))
	}
	const side = 128
	grid, freeGrid := alloc.Make([]worldTileCell411160(nil), side*side)
	t.Cleanup(freeGrid)
	rows, freeRows := alloc.Make([]unsafe.Pointer(nil), side)
	t.Cleanup(freeRows)
	for col := range rows {
		rows[col] = unsafe.Pointer(&grid[col*side])
	}
	head := (*unsafe.Pointer)(worldTileHeadCell411160())
	oldHead, oldCount := *head, floorEditorState.floodCount
	scratch := memmap.Slice(mapgenTileStateBase, floorFloodWorklistOffset)[:floorFloodWorklistLimit*12+4]
	oldScratch := append([]byte(nil), scratch...)
	t.Cleanup(func() {
		*head, floorEditorState.floodCount = oldHead, oldCount
		copy(scratch, oldScratch)
	})
	*head = unsafe.Pointer(&rows[0])
	for _, sample := range cases {
		t.Run(sample.Name, func(t *testing.T) {
			if sample.Control != 0x0e3f {
				t.Fatalf("original x87 control word = %04x", sample.Control)
			}
			clear(grid)
			for i := range grid {
				grid[i].upper.TileIndex = sample.DefaultTile
				grid[i].lower.TileIndex = sample.DefaultTile
			}
			for _, override := range sample.Overrides {
				cell := &grid[int(override[0])*side+int(override[1])]
				if override[2] == 1 {
					cell.upper.TileIndex = override[3]
				} else {
					cell.lower.TileIndex = override[3]
				}
			}
			clear(scratch)
			floorEditorState.floodCount, *floorFloodOverflow() = 17, 1
			brush := mapgenFloorBrush{tileID: 73}
			paint := make([][5]int32, 0, sample.Paint.Count)
			status := floodMapgenFloorEdge_5437E0(sample.Position, &brush, sample.Step,
				func(x, y, layer, tile int32, gotBrush *mapgenFloorBrush, variation int32) {
					if gotBrush != &brush {
						t.Fatal("paint request did not use the original brush")
					}
					paint = append(paint, [5]int32{x, y, layer, tile, variation})
				})
			if status != sample.Result || *floorFloodOverflow() != sample.Overflow || floorEditorState.floodCount != 0 {
				t.Fatalf("result/overflow/remaining = %d/%d/%d, want %d/%d/0",
					status, *floorFloodOverflow(), floorEditorState.floodCount, sample.Result, sample.Overflow)
			}
			if len(paint) != sample.Paint.Count {
				t.Fatalf("observed %d paint requests, want %d", len(paint), sample.Paint.Count)
			}
			worklist := make([][3]int32, sample.Worklist.Count)
			for i := range worklist {
				entry := floorFloodWorklistEntry(int32(i))
				worklist[i] = [3]int32{int32(entry.x), int32(entry.y), int32(entry.layer)}
			}
			check := func(name string, values any, want trace) {
				t.Helper()
				payload, err := json.Marshal(values)
				if err != nil {
					t.Fatal(err)
				}
				sum := sha256.Sum256(payload)
				if digest := hex.EncodeToString(sum[:]); digest != want.SHA256 {
					if want.Count <= 96 {
						t.Logf("%s = %s", name, payload)
					}
					t.Errorf("%s checksum = %s, want %s", name, digest, want.SHA256)
				}
			}
			check("worklist", worklist, sample.Worklist)
			check("paint sequence", paint, sample.Paint)
		})
	}
}
