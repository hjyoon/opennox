package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenStagedPlacementAgainstGameEXE(t *testing.T) {
	// The fixture executes 00504910 and 00504560 with the game's x87
	// control word and records their object creation and waypoint staging.
	type placementCall struct {
		Actor int
		State [3]uint32
	}
	type placementTrace struct {
		Calls []placementCall
		After [][3]uint32
	}
	data, err := os.ReadFile("testdata/mapgen_staged_placement_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name               string
		Delta              [2]int32
		Initial            [][3]uint32
		Count              int
		Change             *struct{ Actor, Next int }
		Objects, Waypoints placementTrace
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 26 {
		t.Fatalf("original comparison has %d cases, want 26", len(cases))
	}
	toPoint := func(raw [3]uint32) types.Pointf {
		return types.Pointf{X: math.Float32frombits(raw[0]), Y: math.Float32frombits(raw[1])}
	}
	stateOf := func(point types.Pointf, flags uint32) [3]uint32 {
		return [3]uint32{math.Float32bits(point.X), math.Float32bits(point.Y), flags}
	}
	assertTrace := func(t *testing.T, result int32, got, want placementTrace) {
		t.Helper()
		if result != 1 || !slices.Equal(got.Calls, want.Calls) || !slices.Equal(got.After, want.After) {
			t.Errorf("placement result=%d calls=%+v final=%x, want 1, %+v and %x",
				result, got.Calls, got.After, want.Calls, want.After)
		}
	}
	totalCalls := 0
	for _, sample := range cases {
		totalCalls += len(sample.Objects.Calls) + len(sample.Waypoints.Calls)
		t.Run("objects/"+sample.Name, func(t *testing.T) {
			units := make([]server.Object, len(sample.Initial))
			index := make(map[*server.Object]int, len(units))
			for i, raw := range sample.Initial {
				units[i] = server.Object{WorldPosition: toPoint(raw), ObjFlags: object.Flags(raw[2])}
				index[&units[i]] = i + 1
			}
			nodes := make([]mapStagedObject, sample.Count+1)
			for i := 1; i < len(nodes); i++ {
				nodes[i].Object = &units[i-1]
				if i+1 < len(nodes) {
					nodes[i].Next = &nodes[i+1]
				}
			}
			var head *mapStagedObject
			if sample.Count != 0 {
				head = &nodes[1]
			}
			var got placementTrace
			result := mapgenPlaceStagedObjects504910(head, sample.Delta[0], sample.Delta[1],
				func(unit *server.Object, point types.Pointf) {
					actor := index[unit]
					if stateOf(point, 0) != stateOf(unit.WorldPosition, 0) {
						t.Errorf("creation for object %d used different coordinates from its world position", actor)
					}
					got.Calls = append(got.Calls, placementCall{actor, stateOf(point, uint32(unit.ObjFlags))})
					if change := sample.Change; len(got.Calls) == 1 && change != nil {
						head.Object = &units[change.Actor-1]
						head.Next = nil
						if change.Next != 0 {
							head.Next = &nodes[change.Next]
						}
					}
				})
			for i := range units {
				got.After = append(got.After, stateOf(units[i].WorldPosition, uint32(units[i].ObjFlags)))
			}
			assertTrace(t, result, got, sample.Objects)
		})
		t.Run("waypoints/"+sample.Name, func(t *testing.T) {
			waypoints := make([]server.Waypoint, len(sample.Initial))
			index := make(map[*server.Waypoint]int, len(waypoints))
			for i, raw := range sample.Initial {
				waypoints[i] = server.Waypoint{WorldPosition: toPoint(raw), Flags: raw[2]}
				index[&waypoints[i]] = i + 1
			}
			nodes := make([]mapStagedWaypoint, sample.Count+1)
			for i := 1; i < len(nodes); i++ {
				nodes[i].Waypoint = &waypoints[i-1]
				if i+1 < len(nodes) {
					nodes[i].Next = &nodes[i+1]
				}
			}
			var head *mapStagedWaypoint
			if sample.Count != 0 {
				head = &nodes[1]
			}
			var got placementTrace
			result := mapgenPlaceStagedWaypoints504560(head, sample.Delta[0], sample.Delta[1], func(waypoint *server.Waypoint) {
				got.Calls = append(got.Calls, placementCall{index[waypoint], stateOf(waypoint.WorldPosition, waypoint.Flags)})
				if change := sample.Change; len(got.Calls) == 1 && change != nil {
					head.Waypoint = &waypoints[change.Actor-1]
					head.Next = nil
					if change.Next != 0 {
						head.Next = &nodes[change.Next]
					}
				}
			})
			for i := range waypoints {
				got.After = append(got.After, stateOf(waypoints[i].WorldPosition, waypoints[i].Flags))
			}
			assertTrace(t, result, got, sample.Waypoints)
		})
	}
	if totalCalls != 160 {
		t.Fatalf("original comparison has %d placement calls, want 160", totalCalls)
	}
}
