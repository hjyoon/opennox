package server

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestWaypointLifetimeAgainstGameEXE(t *testing.T) {
	// GAME.EXE ran the original creation and teardown entries. Only the host
	// allocation and release calls were intercepted to observe their lifetimes.
	data, err := os.ReadFile("testdata/waypoint_lifetime_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Action                  string
		Control                       uint16
		Host                          bool
		Published, Pending, Released  []int
		BucketHeads, AfterBucketHeads [][3]int
		Registrations, Unlinks        [][3]int
		Allocations                   [][2]int
		Index                         uint32
		Position                      [2]uint32
		Target, Created               int
		PublishedAfter, PendingAfter  int
		CountBefore, CountAfter       int
		Nodes                         []struct {
			Index, Flags           uint32
			Position               [2]uint32
			Prev                   int
			Cell                   [2]uint16
			NextBucket, PrevBucket int
		}
		After []*struct {
			Index, Flags           uint32
			Position               [2]uint32
			Next, Prev             int
			Cell                   [2]uint16
			NextBucket, PrevBucket int
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	point := func(words [2]uint32) types.Pointf {
		return types.Ptf(math.Float32frombits(words[0]), math.Float32frombits(words[1]))
	}
	allocationCount, registrations, removals, releases := 0, 0, 0, 0
	for _, tc := range cases {
		allocationCount += len(tc.Allocations)
		registrations += len(tc.Registrations)
		removals += len(tc.Unlinks)
		releases += len(tc.Released)
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Control != 0x0e3f {
				t.Fatalf("original floating-point control word = %#x, want 0x0e3f", tc.Control)
			}
			beforeHost := noxflags.HasGame(noxflags.GameHost)
			setHost := func(host bool) {
				if host {
					noxflags.SetGame(noxflags.GameHost)
				} else {
					noxflags.UnsetGame(noxflags.GameHost)
				}
			}
			setHost(tc.Host)
			t.Cleanup(func() { setHost(beforeHost) })

			var world Server
			world.Map.Init()
			t.Cleanup(world.Map.Free)
			world.WPs.teleportWaypointCount_83C804 = tc.CountBefore

			nodes := make([]*Waypoint, len(tc.Nodes)+1)
			ordinals := map[*Waypoint]int{nil: 0}
			remember := func(i int, waypoint *Waypoint) {
				ordinals[waypoint] = i
				t.Cleanup(func() { alloc.TryFreePtr(unsafe.Pointer(waypoint)) })
			}
			for i := range tc.Nodes {
				waypoint, _ := alloc.New(Waypoint{})
				nodes[i+1] = waypoint
				remember(i+1, waypoint)
			}
			for i, input := range tc.Nodes {
				waypoint := nodes[i+1]
				waypoint.Index, waypoint.Flags = input.Index, input.Flags
				waypoint.WorldPosition = point(input.Position)
				waypoint.WpPrev = nodes[input.Prev]
				waypoint.BucketColumn, waypoint.BucketRow = input.Cell[0], input.Cell[1]
				waypoint.BucketNext, waypoint.BucketPrev = nodes[input.NextBucket], nodes[input.PrevBucket]
			}
			linkList := func(indices []int) *Waypoint {
				if len(indices) == 0 {
					return nil
				}
				for i, id := range indices[:len(indices)-1] {
					nodes[id].WpNext = nodes[indices[i+1]]
				}
				return nodes[indices[0]]
			}
			world.WPs.List = linkList(tc.Published)
			world.WPs.Pending = linkList(tc.Pending)
			for _, bucket := range tc.BucketHeads {
				world.Map.bucketByPos[bucket[0]][bucket[1]].Waypoints = nodes[bucket[2]]
			}

			var created *Waypoint
			switch tc.Action {
			case "create":
				created = world.NewWaypoint(point(tc.Position))
			case "decode":
				created = world.WPs.AllocatePendingWaypoint_579970(int(int32(tc.Index)), point(tc.Position))
			case "stage":
				world.StageWaypoint_579E90(nodes[tc.Target])
			case "unlink":
				world.Map.UnregisterWaypointFromMap_517A70(nodes[tc.Target])
			case "delete":
				world.DeleteMapWaypoints_579DD0()
			default:
				t.Fatalf("unknown original waypoint action %q", tc.Action)
			}
			if created != nil {
				remember(len(nodes), created)
				nodes = append(nodes, created)
			}
			if ordinals[created] != tc.Created || len(nodes) != len(tc.After)+1 {
				t.Fatalf("created node ordinal/node count = %d/%d, want %d/%d", ordinals[created], len(nodes)-1, tc.Created, len(tc.After))
			}
			if world.WPs.List != nodes[tc.PublishedAfter] || world.WPs.Pending != nodes[tc.PendingAfter] ||
				world.WPs.teleportWaypointCount_83C804 != tc.CountAfter {
				t.Errorf("list heads/count = %d/%d/%d, want %d/%d/%d",
					ordinals[world.WPs.List], ordinals[world.WPs.Pending], world.WPs.teleportWaypointCount_83C804,
					tc.PublishedAfter, tc.PendingAfter, tc.CountAfter)
			}

			var released []int
			for i, want := range tc.After {
				waypoint := nodes[i+1]
				_, live := alloc.AllocationSize(unsafe.Pointer(waypoint))
				if !live {
					released = append(released, i+1)
				}
				if live != (want != nil) {
					t.Errorf("waypoint %d live = %t, want %t", i+1, live, want != nil)
					continue
				}
				if !live {
					continue
				}
				position := [2]uint32{math.Float32bits(waypoint.WorldPosition.X), math.Float32bits(waypoint.WorldPosition.Y)}
				if waypoint.Index != want.Index || position != want.Position || waypoint.Flags != want.Flags ||
					waypoint.WpNext != nodes[want.Next] || waypoint.WpPrev != nodes[want.Prev] ||
					[2]uint16{waypoint.BucketColumn, waypoint.BucketRow} != want.Cell ||
					waypoint.BucketNext != nodes[want.NextBucket] || waypoint.BucketPrev != nodes[want.PrevBucket] {
					t.Errorf("waypoint %d index=%#x position=%08x flags=%#x list=%d/%d cell=(%d,%d) bucket=%d/%d, want %+v",
						i+1, waypoint.Index, position, waypoint.Flags, ordinals[waypoint.WpNext], ordinals[waypoint.WpPrev],
						waypoint.BucketColumn, waypoint.BucketRow, ordinals[waypoint.BucketNext], ordinals[waypoint.BucketPrev], want)
				}
			}
			// The allocator tracks ownership, rather than the order of release.
			wantReleased := slices.Clone(tc.Released)
			slices.Sort(wantReleased)
			if !slices.Equal(released, wantReleased) {
				t.Errorf("released node ordinals = %v, want %v", released, wantReleased)
			}
			var heads [][3]int
			for column, rows := range world.Map.bucketByPos {
				for row, bucket := range rows {
					if bucket.Waypoints != nil {
						heads = append(heads, [3]int{column, row, ordinals[bucket.Waypoints]})
					}
				}
			}
			if !slices.Equal(heads, tc.AfterBucketHeads) {
				t.Errorf("spatial bucket heads = %v, want %v", heads, tc.AfterBucketHeads)
			}
		})
	}
	if len(cases) != 13 || allocationCount != 4 || registrations != 2 || removals != 7 || releases != 5 {
		t.Fatalf("capture coverage = %d cases, %d allocations, %d registrations, %d removals and %d releases",
			len(cases), allocationCount, registrations, removals, releases)
	}
}
