package legacy

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenArchedPortalsAgainstGameEXE(t *testing.T) {
	// GAME.EXE 004D4790 scans linked cells and creates portals. Capture the
	// arguments at its grid, wall, object, rectangle, waypoint and room calls.
	data, err := os.ReadFile("testdata/mapgen_arched_portals_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type portalCall struct {
		Kind              string
		Arg, Owner, To    int32
		Cell              [2]int32
		Point, Dest, Size [2]uint32
		Name              string
	}
	var cases []struct {
		Name                string
		Cells               []int32
		Grid                [2]int32
		Bounds              [4]uint32
		NeighborKind, Flags uint32
		Direction           int
		Roll, Threshold     int32
		ThresholdAfterRoll  *int32
		HeadKind, SpawnMask *uint32
		Linked              bool
		NegativeLength      bool
		Length              *int32
		AfterLookup         *[2]int32
		Calls               []portalCall
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 96 {
		t.Fatalf("original comparison has %d portal scans, want 96", len(cases))
	}
	// Standalone legacy tests do not load the application memory blobs.
	stock, err := os.ReadFile("../common/memmap/nox/blobdata/blob_587000.dat")
	if err != nil {
		t.Fatal(err)
	}
	const offset = mapgenOppositeRoomDirectionOffset_5C53E8
	directions := memmap.Slice(0x587000, offset)[:4*4]
	previous := append([]byte(nil), directions...)
	t.Cleanup(func() { copy(directions, previous) })
	copy(directions, stock[offset:offset+len(directions)])

	for _, entry := range cases {
		t.Run(fmt.Sprintf("%s-direction-%d", entry.Name, entry.Direction), func(t *testing.T) {
			room, neighbor, other := &mapgenRankedRoom{}, &mapgenRankedRoom{}, &mapgenRankedRoom{}
			room.kind = 1
			if entry.HeadKind != nil {
				room.kind = legacyUint32(*entry.HeadKind)
			}
			neighbor.kind, neighbor.flags = legacyUint32(entry.NeighborKind), entry.Flags
			other.kind, other.flags = 3, 2
			for i, value := range entry.Bounds {
				room.bounds[i] = legacyUint32(value)
			}
			for i, value := range entry.Grid {
				room.grid[i] = legacyUint32(value)
				room.cellDimensions[i] = mapgenDimension(len(entry.Cells))
			}
			axis := entry.Direction / 2
			if entry.Length != nil {
				room.cellDimensions[axis] = mapgenDimension(*entry.Length)
			}
			if entry.NegativeLength {
				room.cellDimensions[axis] = -1
			}
			room.counts = [4]uint8{1, 1, 1, 1}
			if !entry.Linked {
				room.counts[entry.Direction] = 0
			}
			byCell := [...]*mapgenRankedRoom{nil, neighbor, other}
			owners := map[*mapgenRankedRoom]int32{room: 0, neighbor: 1, other: 2}
			owner := func(candidate *mapgenRankedRoom) int32 {
				id, ok := owners[candidate]
				if !ok {
					t.Fatalf("unexpected room %p", candidate)
				}
				return id
			}
			var calls []portalCall
			var lookups, spawns int
			mask := uint32(0xff)
			if entry.SpawnMask != nil {
				mask = *entry.SpawnMask
			}
			placement := mapgenPortalPlacementAccess{
				removeWall: func(point *mapgenWaypointPoint) legacyInt32 {
					calls = append(calls, portalCall{Kind: "remove", Point: mapgenWaypointBits(*point)})
					return 1
				},
				selectObject: func(name string) {
					calls = append(calls, portalCall{Kind: "select", Name: name})
				},
				placeObject: func(point *mapgenWaypointPoint, direction legacyInt32) {
					calls = append(calls, portalCall{Kind: "spawn", Point: mapgenWaypointBits(*point)})
					if mask&(1<<spawns) != 0 {
						calls = append(calls, portalCall{Kind: "orient", Arg: int32(direction)})
					}
					spawns++
				},
				reserve: func(room *mapgenRankedRoom, point *types.Pointf, width, height float32) {
					calls = append(calls, portalCall{
						Kind: "reserve", Owner: owner(room),
						Point: [2]uint32{math.Float32bits(point.X), math.Float32bits(point.Y)},
						Size:  [2]uint32{math.Float32bits(width), math.Float32bits(height)},
					})
				},
				ensureWaypoint: func(point *mapgenWaypointPoint) *server.Waypoint {
					calls = append(calls, portalCall{Kind: "ensure", Point: mapgenWaypointBits(*point)})
					return nil
				},
				linkWaypoints: func(from, to *mapgenWaypointPoint) bool {
					calls = append(calls, portalCall{Kind: "waypoint-link", Point: mapgenWaypointBits(*from), Dest: mapgenWaypointBits(*to)})
					return true
				},
				addRoomPoint: func(room *mapgenRankedRoom, point *mapgenWaypointPoint) {
					calls = append(calls, portalCall{Kind: "room-point", Owner: owner(room), Point: mapgenWaypointBits(*point)})
				},
				linkRooms: func(from, to *mapgenRankedRoom, direction legacyInt32) {
					calls = append(calls, portalCall{Kind: "room-link", Owner: owner(from), To: owner(to), Arg: int32(direction)})
				},
			}
			threshold := legacyInt32(entry.Threshold)
			mapgenWalkRoomPortals(room, mapgenPortalScanAccess{
				progress: func(code byte) {
					calls = append(calls, portalCall{Kind: "progress", Arg: int32(code)})
				},
				roll: func(lower, upper legacyInt32) legacyInt32 {
					calls = append(calls, portalCall{Kind: "roll", Point: [2]uint32{uint32(lower), uint32(upper)}})
					if entry.ThresholdAfterRoll != nil {
						threshold = legacyInt32(*entry.ThresholdAfterRoll)
					}
					return legacyInt32(entry.Roll)
				},
				threshold: func() legacyInt32 { return threshold },
				lookup: func(cell [2]int32) *mapgenRankedRoom {
					if lookups >= len(entry.Cells) {
						t.Fatalf("unexpected lookup %d at %v", lookups, cell)
					}
					calls = append(calls, portalCall{Kind: "lookup", Cell: cell})
					if change := entry.AfterLookup; change != nil && int32(lookups) == change[0] {
						room.cellDimensions[axis] = mapgenDimension(change[1])
					}
					found := byCell[entry.Cells[lookups]]
					lookups++
					return found
				},
				placement: placement,
			})
			for i := 0; i < min(len(calls), len(entry.Calls)); i++ {
				if calls[i] != entry.Calls[i] {
					t.Fatalf("call %d: %+v, want %+v", i, calls[i], entry.Calls[i])
				}
			}
			if len(calls) != len(entry.Calls) {
				t.Fatalf("%d calls, want %d", len(calls), len(entry.Calls))
			}
		})
	}
}
