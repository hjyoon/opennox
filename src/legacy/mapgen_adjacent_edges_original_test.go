package legacy

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"testing"
)

func TestMapgenAdjacentEdgesAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00524FB0 reserves the open edge and repairs its wall
	// endpoints. 00525570 uses the same near coordinate to choose doors.
	// FLD/FST signaling-NaN results were also checked with x87 on macOS x86.
	data, err := os.ReadFile("testdata/mapgen_adjacent_edges_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type call struct {
		Kind  int
		Arg   int32
		Point [2]uint32
		Size  [2]uint32
	}
	var cases []struct {
		Name        string
		Room, Other [4]uint32
		Cells       [2]int32
		OtherCells  [2]int32
		Size        [2]uint32
		OtherSize   [2]uint32
		Direction   int32
		Move        *[4]uint32
		Recount     *[2][2]int32
		Reservation []call
		Result      int32
		Doors       [2][]call
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 70 {
		t.Fatalf("original comparison has %d connections, want 70", len(cases))
	}

	geometry := func(bounds [4]uint32, cells [2]int32, size [2]uint32) mapgenRoomGeometry {
		var out mapgenRoomGeometry
		for i := range out.bounds {
			out.bounds[i] = legacyUint32(bounds[i])
		}
		for i := range out.dimensions {
			out.cellDimensions[i] = mapgenDimension(cells[i])
			out.dimensions[i] = legacyUint32(size[i])
		}
		return out
	}
	for _, entry := range cases {
		name := fmt.Sprintf("%s-direction-%d-move-%t", entry.Name, entry.Direction, entry.Move != nil)
		t.Run(name, func(t *testing.T) {
			room := geometry(entry.Room, entry.Cells, entry.Size)
			neighbor := geometry(entry.Other, entry.OtherCells, entry.OtherSize)
			direction := legacyInt32(entry.Direction)

			var calls []call
			junctions := 0
			result := mapgenWalkAdjacentReservation(&room, &neighbor, direction,
				func(point *mapgenWaypointPoint, width, height float32) {
					calls = append(calls, call{
						Kind: 0, Point: mapgenWaypointBits(*point),
						Size: [2]uint32{math.Float32bits(width), math.Float32bits(height)},
					})
					if entry.Recount != nil {
						for i := range room.cellDimensions {
							room.cellDimensions[i] = mapgenDimension(entry.Recount[0][i])
							neighbor.cellDimensions[i] = mapgenDimension(entry.Recount[1][i])
						}
					}
				}, func(point *mapgenWaypointPoint, count legacyInt32, axis int) {
					calls = append(calls, call{Kind: axis + 1, Point: mapgenWaypointBits(*point), Arg: int32(count)})
				}, func(point *mapgenWaypointPoint) legacyInt32 {
					calls = append(calls, call{Kind: 3, Point: mapgenWaypointBits(*point)})
					if junctions == 0 && entry.Move != nil {
						for i, value := range entry.Move {
							room.bounds[i] = legacyUint32(value)
						}
					}
					junctions++
					return legacyInt32(16 + junctions)
				})
			if int32(result) != entry.Result || !slices.Equal(calls, entry.Reservation) {
				t.Errorf("reservation returned %d and called %+v; want %d and %+v", result, calls, entry.Result, entry.Reservation)
			}

			room = geometry(entry.Room, entry.Cells, entry.Size)
			neighbor = geometry(entry.Other, entry.OtherCells, entry.OtherSize)
			for opened, want := range entry.Doors {
				var calls []call
				mapgenWalkAdjacentDoor(&room, &neighbor, direction,
					func(point *mapgenWaypointPoint, span legacyInt32, axis int, double bool) legacyInt32 {
						kind := axis * 2
						placed := legacyInt32(1)
						if double {
							kind++
							placed = legacyInt32(opened)
						}
						calls = append(calls, call{Kind: kind, Point: mapgenWaypointBits(*point), Arg: int32(span)})
						return placed
					})
				if !slices.Equal(calls, want) {
					t.Errorf("double door result %d produced calls %+v, want %+v", opened, calls, want)
				}
			}
		})
	}
}
