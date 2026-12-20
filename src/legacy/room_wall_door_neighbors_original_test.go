package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"
)

func TestRoomWallDoorNeighborsAgainstGameEXE(t *testing.T) {
	// Actual GAME.EXE reservation and door loops with their geometry calls
	// observed at 00524FB0 and 00525570.
	data, err := os.ReadFile("testdata/room_wall_door_neighbors_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name               string
		Kind               uint32
		Sides              [4][]int
		Counts             [4]uint8
		Change             *[2]uint8
		Reservation, Doors [][2]int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 7 {
		t.Fatalf("original neighbor cases = %d, want 7", len(cases))
	}
	for _, sample := range cases {
		t.Run(sample.Name, func(t *testing.T) {
			for _, callSite := range []struct {
				Name string
				Want [][2]int
			}{{"wall reservation", sample.Reservation}, {"door placement", sample.Doors}} {
				t.Run(callSite.Name, func(t *testing.T) {
					var room mapgenRankedRoom
					room.kind, room.counts = legacyUint32(sample.Kind), sample.Counts
					neighbors := make(map[int]*mapgenRankedRoom)
					ordinals := make(map[*mapgenRankedRoom]int)
					t.Cleanup(func() {
						for _, neighbor := range neighbors {
							forgetMapgenPointer(unsafe.Pointer(neighbor))
						}
					})
					for side, slots := range sample.Sides {
						for slot, number := range slots {
							neighbor := neighbors[number]
							if neighbor == nil {
								neighbor = &mapgenRankedRoom{}
								neighbor.kind = 1
								neighbors[number] = neighbor
								ordinals[neighbor] = number
							}
							room.links[side][slot] = mapgenRankedRoomToken(neighbor)
						}
					}
					var calls [][2]int
					mapgenVisitRoomNeighbors(&room, false, func(neighbor *mapgenRankedRoom, direction legacyInt32) {
						calls = append(calls, [2]int{int(direction), ordinals[neighbor]})
						if len(calls) == 1 && sample.Change != nil {
							change := *sample.Change
							room.counts[change[0]] = change[1]
						}
					})
					if !slices.Equal(calls, callSite.Want) {
						t.Fatalf("neighbor calls = %v, want %v", calls, callSite.Want)
					}
				})
			}
		})
	}
}
