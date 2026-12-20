package legacy

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"unsafe"
)

func TestMapgenWorldTransformAgainstGameEXE(t *testing.T) {
	testMapgenWorldTransformAgainstGameEXE(t, mapgenFixWorldCoords_4D3D90, mapgenInvertWorldCoords_4D3E30)
}

func testMapgenWorldTransformAgainstGameEXE(t *testing.T, forward, inverse func(*mapgenWorldPoint, *mapgenWorldPoint) bool) {
	t.Helper()
	// GAME.EXE 004D3D90 and 004D3E30 used the gameplay x87 control word.
	// The reference includes separate, equal and overlapping point addresses.
	data, err := os.ReadFile("testdata/mapgen_world_transform_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Direction     string
		Source, Destination int
		Before, After       [8]uint32
		Result              int32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 950 {
		t.Fatalf("original coordinate transforms = %d, want 950", len(cases))
	}
	for _, sample := range cases {
		t.Run(sample.Name, func(t *testing.T) {
			var words [8]float32
			for i, bits := range sample.Before {
				words[i] = math.Float32frombits(bits)
			}
			pointAt := func(index int) *mapgenWorldPoint {
				if index < 0 {
					return nil
				}
				return (*mapgenWorldPoint)(unsafe.Pointer(&words[index]))
			}
			input, output := pointAt(sample.Source), pointAt(sample.Destination)
			var result bool
			switch sample.Direction {
			case "forward":
				result = forward(input, output)
			case "inverse":
				result = inverse(input, output)
			default:
				t.Fatalf("unknown transform %q", sample.Direction)
			}
			got := [8]uint32{}
			for i, value := range words {
				got[i] = math.Float32bits(value)
			}
			if int32(bool2int(result)) != sample.Result || got != sample.After {
				t.Errorf("return=%t words=%08x, want return=%d words=%08x",
					result, got, sample.Result, sample.After)
			}
		})
	}
}
