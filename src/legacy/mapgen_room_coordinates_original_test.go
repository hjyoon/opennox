package legacy

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"unsafe"
)

func TestMapgenRoomCoordinatesAgainstGameEXE(t *testing.T) {
	testMapgenRoomCoordinatesAgainstGameEXE(t, roundMapgenGridPoint_520DF0,
		setMapgenRoomPosition_521880, updateMapgenRoomBounds_521850)
}

func testMapgenRoomCoordinatesAgainstGameEXE(t *testing.T,
	round func(*mapgenWaypointPoint, *[2]legacyUint32) int64,
	position func(*mapgenRoomGeometry, *mapgenWaypointPoint) *mapgenRoomGeometry,
	updateBounds func(*mapgenRoomGeometry) *mapgenRoomGeometry,
) {
	t.Helper()
	// GAME.EXE 00520DF0, 00521850 and 00521880 ran with the gameplay
	// x87 control word. The overlapping inputs stay inside the test buffers.
	// One overlapping signaling-NaN result was checked with the original
	// FLD, FADD and FSTP sequence on the local x86 execution path.
	data, err := os.ReadFile("testdata/mapgen_room_coordinates_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples struct {
		Grid []struct {
			Name, Before, After string
			Input, Output       int
			Return              int64
		}
		Room []struct {
			Name, Before, After string
			Room, Input         int
		}
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples.Grid) != 320 || len(samples.Room) != 222 {
		t.Fatalf("original cases: grid=%d room=%d, want 320/222", len(samples.Grid), len(samples.Room))
	}
	gridOverlap := 0
	for _, sample := range samples.Grid {
		if delta := sample.Output - sample.Input; delta > -8 && delta < 8 {
			gridOverlap++
		}
		t.Run("grid/"+sample.Name, func(t *testing.T) {
			memory, err := hex.DecodeString(sample.Before)
			if err != nil {
				t.Fatal(err)
			}
			point := (*mapgenWaypointPoint)(unsafe.Pointer(&memory[sample.Input]))
			grid := (*[2]legacyUint32)(unsafe.Pointer(&memory[sample.Output]))
			result := round(point, grid)
			if got := hex.EncodeToString(memory); got != sample.After || result != sample.Return {
				t.Errorf("return=%d buffer=%s, want return=%d buffer=%s", result, got, sample.Return, sample.After)
			}
		})
	}
	roomOverlap := 0
	for _, sample := range samples.Room {
		if sample.Input >= 0 && sample.Input < sample.Room+int(unsafe.Sizeof(mapgenRoomGeometry{})) && sample.Input+8 > sample.Room {
			roomOverlap++
		}
		t.Run("room/"+sample.Name, func(t *testing.T) {
			memory, err := hex.DecodeString(sample.Before)
			if err != nil {
				t.Fatal(err)
			}
			room := (*mapgenRoomGeometry)(unsafe.Pointer(&memory[sample.Room]))
			var result *mapgenRoomGeometry
			if sample.Input < 0 {
				result = updateBounds(room)
			} else {
				point := (*mapgenWaypointPoint)(unsafe.Pointer(&memory[sample.Input]))
				result = position(room, point)
			}
			if result != room {
				t.Error("returned a different room pointer")
			}
			if got := hex.EncodeToString(memory); got != sample.After {
				t.Errorf("buffer=%s, want %s", got, sample.After)
			}
		})
	}
	if gridOverlap != 60 || roomOverlap != 84 {
		t.Errorf("original overlap cases: grid=%d room=%d, want 60/84", gridOverlap, roomOverlap)
	}
}
