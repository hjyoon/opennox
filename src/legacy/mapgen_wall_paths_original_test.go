package legacy

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"testing"
)

func TestMapgenWallPathsAgainstGameEXE(t *testing.T) {
	// Original 00524E00, 00524500/00524550, 00525330/00525370,
	// and 005253B0 with the drawing and lookup calls observed.
	data, err := os.ReadFile("testdata/mapgen_wall_paths_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type call struct {
		Kind  int
		Arg   int32
		Point [2]uint32
	}
	var cases struct {
		Boundaries []struct {
			Name   string
			Bounds [4]uint32
			Cells  [2]int32
			Calls  []call
		}
		Strips []struct {
			Name   string
			Origin [2]uint32
			Axis   int
			Count  int32
			Points [][2]uint32
		}
		Junctions []struct {
			Name       string
			Origin     [2]uint32
			NextOrigin *[2]uint32
			Mask       int32
			Lookup     [][2]uint32
			Calls      []call
			Result     int32
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases.Boundaries) != 18 || len(cases.Strips) != 70 || len(cases.Junctions) != 113 {
		t.Fatalf("original comparison has %d boundaries, %d strips and %d junctions",
			len(cases.Boundaries), len(cases.Strips), len(cases.Junctions))
	}

	point := func(bits [2]uint32) mapgenWaypointPoint {
		return mapgenWaypointPoint{x: mapgenRoomFloat(legacyUint32(bits[0])), y: mapgenRoomFloat(legacyUint32(bits[1]))}
	}
	for _, entry := range cases.Boundaries {
		name := fmt.Sprintf("boundary/%s/%dx%d", entry.Name, entry.Cells[0], entry.Cells[1])
		t.Run(name, func(t *testing.T) {
			var room mapgenRoomGeometry
			for i, bits := range entry.Bounds {
				room.bounds[i] = legacyUint32(bits)
			}
			room.cellDimensions = [2]mapgenDimension{mapgenDimension(entry.Cells[0]), mapgenDimension(entry.Cells[1])}
			var calls []call
			mapgenWalkRoomBoundary(&room, func(at *mapgenWaypointPoint, direction legacyInt32) {
				calls = append(calls, call{Kind: 0, Arg: int32(direction), Point: mapgenWaypointBits(*at)})
			}, func(at *mapgenWaypointPoint, count legacyInt32, axis int) {
				calls = append(calls, call{Kind: axis + 1, Arg: int32(count), Point: mapgenWaypointBits(*at)})
			})
			if !slices.Equal(calls, entry.Calls) {
				t.Errorf("boundary calls = %+v, want %+v", calls, entry.Calls)
			}
		})
	}
	for _, entry := range cases.Strips {
		name := fmt.Sprintf("strip/%s/%d/%d", entry.Name, entry.Axis, entry.Count)
		t.Run(name, func(t *testing.T) {
			origin := point(entry.Origin)
			var visits [][2]uint32
			mapgenWalkWallStrip([2]float32{float32(origin.x), float32(origin.y)}, entry.Count, entry.Axis, func(at [2]float32) {
				visits = append(visits, [2]uint32{math.Float32bits(at[0]), math.Float32bits(at[1])})
			})
			if !slices.Equal(visits, entry.Points) {
				t.Errorf("strip points = %08x, want %08x", visits, entry.Points)
			}
		})
	}
	for _, entry := range cases.Junctions {
		name := fmt.Sprintf("junction/%s/%d", entry.Name, entry.Mask)
		t.Run(name, func(t *testing.T) {
			origin := point(entry.Origin)
			var lookups [][2]uint32
			var calls []call
			result := mapgenDrawWallJunction(&origin, func(at *mapgenWaypointPoint) bool {
				index := len(lookups)
				lookups = append(lookups, mapgenWaypointBits(*at))
				if index == 0 && entry.NextOrigin != nil {
					origin = point(*entry.NextOrigin)
				}
				return entry.Mask&(1<<index) != 0
			}, func(at *mapgenWaypointPoint, direction legacyInt32) legacyInt32 {
				calls = append(calls, call{Kind: 0, Arg: int32(direction), Point: mapgenWaypointBits(*at)})
				return 1
			})
			if !slices.Equal(lookups, entry.Lookup) {
				t.Errorf("junction lookups = %08x, want %08x", lookups, entry.Lookup)
			}
			if int32(result) != entry.Result || !slices.Equal(calls, entry.Calls) {
				t.Errorf("junction result = %d, calls = %+v; want %d, %+v", result, calls, entry.Result, entry.Calls)
			}
		})
	}
}
