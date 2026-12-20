package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestMapgenDoorPlacementAgainstGameEXE(t *testing.T) {
	// The four door constructors at 00525690, 00525740, 00525830, and
	// 005258E0 call the strip, wall removal, object selection, and spawn routines.
	data, err := os.ReadFile("testdata/mapgen_door_placement_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type call struct {
		Kind  string
		Arg   int32
		Point [2]uint32
		Name  string
	}
	var cases []struct {
		Name             string
		Input            [2]uint32
		Span             int32
		Axis             int
		Double           bool
		Allocates        [2]bool
		Names            [2]string
		ReplacementNames [2]string
		SwitchDecor      bool
		AfterStrip       *[2]uint32
		AfterSpawn       *[2]uint32
		Result           int32
		Calls            []call
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 76 {
		t.Fatalf("original comparison has %d placements, want 76", len(cases))
	}
	pointFromBits := func(bits [2]uint32) mapgenWaypointPoint {
		return mapgenWaypointPoint{x: mapgenRoomFloat(legacyUint32(bits[0])), y: mapgenRoomFloat(legacyUint32(bits[1]))}
	}
	encodeName := func(text string) (name [60]mapgenDecorChar) {
		for i := 0; i < len(text); i++ {
			name[i] = mapgenDecorChar(text[i])
		}
		return name
	}
	for _, entry := range cases {
		t.Run(fmt.Sprintf("%s-axis-%d-double-%t", entry.Name, entry.Axis, entry.Double), func(t *testing.T) {
			slot := 0
			if entry.Double {
				slot = 1
			}
			name := encodeName(entry.Names[slot])
			replacement := encodeName(entry.ReplacementNames[slot])
			liveName := &name[0]
			start := pointFromBits(entry.Input)
			var calls []call
			spawns := 0
			result := mapgenPlaceDecoratedDoor(&start, legacyInt32(entry.Span), entry.Axis, entry.Double, mapgenDoorPlacementAccess{
				name: func() *mapgenDecorChar { return liveName },
				placeStrip: func(point *mapgenWaypointPoint, count legacyInt32, axis int) legacyInt32 {
					if axis != entry.Axis {
						t.Fatalf("strip axis = %d, want %d", axis, entry.Axis)
					}
					calls = append(calls, call{Kind: "strip", Point: mapgenWaypointBits(*point), Arg: int32(count)})
					if entry.AfterStrip != nil {
						*point = pointFromBits(*entry.AfterStrip)
					}
					return 0
				},
				removeWall: func(point *mapgenWaypointPoint) legacyInt32 {
					calls = append(calls, call{Kind: "remove", Point: mapgenWaypointBits(*point)})
					if entry.SwitchDecor {
						liveName = &replacement[0]
					}
					return 0
				},
				selectObject: func(name string) {
					calls = append(calls, call{Kind: "select", Name: name})
				},
				placeObject: func(point *mapgenWaypointPoint, direction legacyInt32) {
					if spawns >= len(entry.Allocates) {
						t.Fatal("unexpected third door object")
					}
					calls = append(calls, call{Kind: "spawn", Point: mapgenWaypointBits(*point)})
					if spawns == 0 && entry.AfterSpawn != nil {
						*point = pointFromBits(*entry.AfterSpawn)
					}
					if entry.Allocates[spawns] {
						calls = append(calls, call{Kind: "orient", Arg: int32(direction)})
					}
					spawns++
				},
			})
			if int32(result) != entry.Result || !slices.Equal(calls, entry.Calls) {
				t.Errorf("door returned %d and called %+v; want %d and %+v", result, calls, entry.Result, entry.Calls)
			}
		})
	}
}
