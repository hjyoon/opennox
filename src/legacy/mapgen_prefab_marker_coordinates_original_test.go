package legacy

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
	"unsafe"
)

func TestMapgenPrefabMarkerCoordinatesAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00526350–005264BA offsets, converts and stores an exit marker.
	data, err := os.ReadFile("testdata/mapgen_prefab_marker_coordinates_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []struct {
		Input, Shifted [2]uint32
		Grid           [2]int32
		Direction      int
		Marker         [4]int32
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 166 {
		t.Fatalf("original marker cases=%d, want 166", len(samples))
	}
	markerIDs := [mapgenPrefabDirections5262F0]uint32{101, 202, 303, 404}
	for i, sample := range samples {
		t.Run(fmt.Sprintf("marker-%03d", i), func(t *testing.T) {
			var theme [mapgenThemeWordCount]legacyUint32
			theme[3], theme[4] = 2, 2
			var prefab mapgenThemePrefabRecord
			deps := mapgenPrefabRuntimeDeps5262F0(unsafe.Pointer(&theme), unsafe.Pointer(&prefab))
			deps.lookup = func() int32 { return 7 }
			deps.load = func(int32) {}
			deps.width = func(int32) float32 { return 64.5 }
			deps.height = func(int32) float32 { return 96.25 }
			markerExtent := uint32(0xCAFE0000) | markerIDs[sample.Direction]
			deps.firstObject = func() unsafe.Pointer { return unsafe.Pointer(&markerExtent) }
			deps.nextObject = func(unsafe.Pointer) unsafe.Pointer { return nil }
			deps.position = func(unsafe.Pointer) mapgenPrefabFloatPoint5262F0 {
				return mapgenPrefabFloatPoint5262F0{x: math.Float32frombits(sample.Input[0]), y: math.Float32frombits(sample.Input[1])}
			}
			deps.extent = func(unsafe.Pointer) uint32 { return markerExtent }
			for direction, id := range markerIDs {
				deps.markerID[direction] = func() uint32 { return id }
			}
			round := deps.round
			rounds := 0
			deps.round = func(point mapgenPrefabFloatPoint5262F0) mapgenPrefabIntPoint5262F0 {
				rounds++
				if shifted := [2]uint32{math.Float32bits(point.x), math.Float32bits(point.y)}; shifted != sample.Shifted {
					t.Errorf("shifted point=%08x, want %08x for input %08x", shifted, sample.Shifted, sample.Input)
				}
				grid := round(point)
				if got := [2]int32{grid.x, grid.y}; got != sample.Grid {
					t.Errorf("grid=%v, want %v for input %08x", got, sample.Grid, sample.Input)
				}
				return grid
			}
			if !mapgenAnalyzePrefabWithDeps5262F0(deps) || rounds != 1 {
				t.Fatalf("archive marker was not analyzed once, coordinate conversions=%d", rounds)
			}
			for direction, marker := range prefab.markers {
				var want [4]int32
				if direction == sample.Direction {
					want = sample.Marker
				}
				if got := [4]int32{marker.x, marker.y, marker.count, marker.present}; got != want {
					t.Errorf("marker slot %d=%v, want %v", direction, got, want)
				}
			}
		})
	}
}
