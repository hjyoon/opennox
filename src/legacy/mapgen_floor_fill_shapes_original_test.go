package legacy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
	"unsafe"
)

func TestMapgenFloorFillShapesAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00524950, 005249C0 and 00524B50 ran with the gameplay x87
	// control word. The tile, RNG and edge callbacks were recorded at their
	// call boundaries, and RNG results are replayed in the Go path.
	data, err := os.ReadFile("testdata/floor_fill_shapes_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Shape    string
		Position [2]uint32
		Size     [2]int32
		Control  uint16
		Events   []json.RawMessage
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 41 {
		t.Fatalf("original floor fill cases = %d, want 41", len(cases))
	}
	kinds := map[string]uint32{
		"rectangle": mapgenFloorRectangle,
		"beveled":   mapgenFloorBeveled,
		"irregular": mapgenFloorIrregular,
	}
	for i, sample := range cases {
		name := fmt.Sprintf("%02d-%s-%dx%d", i, sample.Shape, sample.Size[0], sample.Size[1])
		t.Run(name, func(t *testing.T) {
			kind, ok := kinds[sample.Shape]
			if !ok || sample.Control != 0x0e3f {
				t.Fatalf("unexpected original shape %q or x87 control word %04x", sample.Shape, sample.Control)
			}
			area := mapgenFloorFillArea{
				origin: mapgenWorldPoint{x: math.Float32frombits(sample.Position[0]), y: math.Float32frombits(sample.Position[1])},
				width:  sample.Size[0],
				height: sample.Size[1],
			}
			var fill mapgenDecorFill
			var next int
			record := func(fields ...any) {
				t.Helper()
				if next >= len(sample.Events) {
					t.Fatalf("unexpected callback %v", fields)
				}
				actual, err := json.Marshal(fields)
				if err != nil {
					t.Fatal(err)
				}
				var expected bytes.Buffer
				if err := json.Compact(&expected, sample.Events[next]); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(actual, expected.Bytes()) {
					t.Errorf("callback %d = %s, want %s", next, actual, expected.Bytes())
				}
				next++
			}
			const edgeResult = 81
			result := placeMapgenFloorFill(&fill, area, kind, mapgenFloorFillOps{
				selectTile: func(name *byte) int32 {
					if name != (*byte)(unsafe.Pointer(&fill.tile_name[0])) {
						t.Fatal("selected a different tile name")
					}
					record("select-tile")
					return 1
				},
				rectangle: func(at mapgenWorldPoint, width, height int32) {
					record("rectangle", math.Float32bits(at.x), math.Float32bits(at.y), width, height)
				},
				column: func(at mapgenWorldPoint, height int32) {
					record("column", math.Float32bits(at.x), math.Float32bits(at.y), height)
				},
				random: func(low, high int32) int32 {
					if next >= len(sample.Events) {
						t.Fatal("unexpected random draw")
					}
					var event []json.RawMessage
					var value int32
					if err := json.Unmarshal(sample.Events[next], &event); err != nil || len(event) != 4 {
						t.Fatalf("expected a recorded random draw at callback %d, got %s", next, sample.Events[next])
					}
					if err := json.Unmarshal(event[3], &value); err != nil || value < low || value > high {
						t.Fatalf("invalid original random result %s for [%d,%d]", event[3], low, high)
					}
					record("random", low, high, value)
					return value
				},
				selectEdge: func(name *byte) int32 {
					if name != (*byte)(unsafe.Pointer(&fill.object_name[0])) {
						t.Fatal("selected a different edge name")
					}
					record("select-edge")
					return 1
				},
				paintEdge: func(at *mapgenWorldPoint) int32 {
					record("edge", math.Float32bits(at.x), math.Float32bits(at.y))
					return edgeResult
				},
			})
			if next != len(sample.Events) {
				t.Fatalf("observed %d callbacks, want %d", next, len(sample.Events))
			}
			wantResult := int32(edgeResult)
			if len(sample.Events) == 0 {
				wantResult = 0
			}
			if result != wantResult {
				t.Errorf("fill returned %d, want %d", result, wantResult)
			}
		})
	}
}
