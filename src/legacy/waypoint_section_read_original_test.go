package legacy

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type waypointSectionReadTestServer506260 struct {
	Server
	world *server.Server
}

func (s waypointSectionReadTestServer506260) S() *server.Server {
	return s.world
}

func TestMapWaypointSectionReadAgainstGameEXE(t *testing.T) {
	// The GAME.EXE reader at 00506260 used the original allocation and
	// placement functions, with deterministic memory and section input.
	data, err := os.ReadFile("testdata/waypoint_section_read_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type waypointRecord struct {
		Index, Flags uint32
		Words        [2]uint32
		NameHex      string
		Generated    bool
		Links        [][2]uint32
	}
	var cases []struct {
		Name, Wire                            string
		Control                               uint16
		Consumed, Success                     int
		Reads                                 []int
		Region                                *[8]int32
		Wall                                  [2]uint32
		Generated                             bool
		EnableGenerationDuringFirstAllocation bool
		Waypoints                             []waypointRecord
		Pending, Staged                       []uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	recordCount, readCount := 0, 0
	for _, tc := range cases {
		recordCount += len(tc.Waypoints)
		readCount += len(tc.Reads)
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Control != 0x0e3f {
				t.Fatalf("original waypoint control word = %#x, want 0x0e3f", tc.Control)
			}
			gotConsumed := 0
			for _, size := range tc.Reads {
				gotConsumed += size
			}
			if gotConsumed != tc.Consumed {
				t.Fatalf("original read sizes total %d, want %d", gotConsumed, tc.Consumed)
			}
			wire, err := hex.DecodeString(tc.Wire)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "waypoints-section.bin")
			if err := os.WriteFile(path, wire, 0o600); err != nil {
				t.Fatal(err)
			}
			section, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { section.Close() })

			var world server.Server
			gameServer := waypointSectionReadTestServer506260{world: &world}
			oldGet, oldStageHead := GetServer, mapStaging.waypointHead
			origin := mapWallGridOrigin_426A70()
			oldOrigin := *origin
			oldGeneration := noxflags.HasGame(noxflags.GameMapGeneration)
			setGeneration := func(enabled bool) {
				if enabled {
					noxflags.SetGame(noxflags.GameMapGeneration)
				} else {
					noxflags.UnsetGame(noxflags.GameMapGeneration)
				}
			}
			t.Cleanup(func() {
				for wp := world.WPs.FirstPendingWaypoint_579890(); wp != nil; {
					next := wp.Next()
					alloc.Free(wp)
					wp = next
				}
				FreeMapgenWaypointList503F40(true)
				GetServer, mapStaging.waypointHead = oldGet, oldStageHead
				*origin = oldOrigin
				setGeneration(oldGeneration)
			})
			mapStaging.waypointHead = nil
			SetMapWallOrigin_426A80(tc.Wall[0], tc.Wall[1])
			setGeneration(tc.Generated)
			ordinaryAllocations := 0
			GetServer = func() Server {
				ordinaryAllocations++
				if tc.EnableGenerationDuringFirstAllocation {
					setGeneration(true)
				}
				return gameServer
			}
			var region *ntype.MapRegionCorners
			if c := tc.Region; c != nil {
				region = &ntype.MapRegionCorners{
					North: ntype.Point32{X: c[0], Y: c[1]},
					West:  ntype.Point32{X: c[2], Y: c[3]},
					East:  ntype.Point32{X: c[4], Y: c[5]},
					South: ntype.Point32{X: c[6], Y: c[7]},
				}
			}
			if err := Nox_server_mapRWWaypoints_506260(section, region); (err == nil) != (tc.Success == 1) {
				t.Fatalf("waypoint section returned %v, original result %d", err, tc.Success)
			}
			remainder := make([]byte, len(wire)-tc.Consumed)
			if _, err := io.ReadFull(section, remainder); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(remainder, wire[tc.Consumed:]) {
				t.Fatalf("unconsumed section suffix = %x, want %x", remainder, wire[tc.Consumed:])
			}
			if ordinaryAllocations != len(tc.Pending) {
				t.Fatalf("ordinary allocations = %d, want %d", ordinaryAllocations, len(tc.Pending))
			}
			records := make(map[uint32]waypointRecord, len(tc.Waypoints))
			for _, wp := range tc.Waypoints {
				records[wp.Index] = wp
			}
			checkList := func(first *server.Waypoint, indices []uint32, generated bool) {
				t.Helper()
				for _, index := range indices {
					if first == nil || first.Index != index {
						t.Fatalf("next generated=%t waypoint = %v, want index %#x", generated, first, index)
					}
					want, ok := records[index]
					if !ok || want.Generated != generated {
						t.Fatalf("missing or incorrectly classified original waypoint %#x", index)
					}
					got := waypointRecord{
						Index: first.Index, Flags: first.Flags,
						Words:   [2]uint32{math.Float32bits(first.WorldPosition.X), math.Float32bits(first.WorldPosition.Y)},
						NameHex: hex.EncodeToString([]byte(first.Name())), Generated: generated,
					}
					for i := range first.Links[:first.LinkCount] {
						got.Links = append(got.Links, [2]uint32{first.PendingLinkIndices[i], uint32(first.Links[i].LinkFlags)})
					}
					if got.Flags != want.Flags || got.Words != want.Words || got.NameHex != want.NameHex || !slices.Equal(got.Links, want.Links) {
						t.Errorf("waypoint %#x = %+v, want %+v", index, got, want)
					}
					delete(records, index)
					first = first.Next()
				}
				if first != nil {
					t.Errorf("unexpected generated=%t waypoint %#x", generated, first.Index)
				}
			}
			checkList(world.WPs.FirstPendingWaypoint_579890(), tc.Pending, false)
			var firstStaged *server.Waypoint
			if head := mapStaging.waypointHead; head != nil {
				firstStaged = head.Waypoint
			}
			checkList(firstStaged, tc.Staged, true)
			if len(records) != 0 {
				t.Errorf("%d original waypoint records were not visited", len(records))
			}
		})
	}
	if len(cases) != 12 || recordCount != 12 || readCount != 177 {
		t.Fatalf("capture coverage = %d sections, %d waypoints, %d field reads", len(cases), recordCount, readCount)
	}
}
