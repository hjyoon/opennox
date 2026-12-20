package legacy

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

func TestMapgenHallPlacementAgainstGameEXE(t *testing.T) {
	// GAME.EXE 004D53B0 saves the outward coordinate before placing
	// the hall. Its two turn branches and the straight continuation
	// save both coordinates before positioning the next segment.
	data, err := os.ReadFile("testdata/mapgen_hall_placement_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name       string
		Kind       uint32
		Position   [2]uint32
		Dimensions [2]uint32
		Child      [2]uint32
		Beyond     [2]uint32
		Sides      [2][2]uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 64 {
		t.Fatalf("original comparison has %d cases, want 64", len(cases))
	}
	for _, entry := range cases {
		t.Run(fmt.Sprintf("%s-kind-%d", entry.Name, entry.Kind), func(t *testing.T) {
			var parent, child mapgenRoomGeometry
			for axis := range parent.position {
				parent.position[axis] = legacyUint32(entry.Position[axis])
				parent.dimensions[axis] = legacyUint32(entry.Dimensions[axis])
				child.dimensions[axis] = legacyUint32(entry.Child[axis])
			}
			beyond := mapgenPositionBeyond(legacyUint32(entry.Kind), &parent, &child)
			if got := mapgenWaypointBits(beyond); got != entry.Beyond {
				t.Errorf("outward point = %08x, want %08x", got, entry.Beyond)
			}
			for side, left := range [...]bool{true, false} {
				point := mapgenPositionAlongSide(legacyUint32(entry.Kind), &parent, &child, left)
				if got := mapgenWaypointBits(point); got != entry.Sides[side] {
					t.Errorf("left=%v turn point = %08x, want %08x", left, got, entry.Sides[side])
				}
			}
		})
	}
}

func mapgenWaypointBits(point mapgenWaypointPoint) [2]uint32 {
	return [2]uint32{math.Float32bits(float32(point.x)), math.Float32bits(float32(point.y))}
}
