package server

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestMapWaypointPublicationAgainstGameEXE(t *testing.T) {
	// GAME.EXE 005799C0 ran with its actual link-mask aggregator and spatial
	// registration routine on a 70 by 70 map index.
	data, err := os.ReadFile("testdata/waypoint_publication_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                       string
		Control                    uint16
		Host                       bool
		Pending, Published         []int
		FinalList                  []int
		BucketHeads, Registrations [][3]int
		AfterBucketHeads           [][3]int
		MaskPass                   [][2]int
		Nodes                      []struct {
			Index, Flags           uint32
			Words                  [2]uint32
			Prev                   int
			Links                  [][2]int
			Mask                   byte
			Cell                   [2]uint16
			NextBucket, PrevBucket int
		}
		After []struct {
			Flags                  uint32
			Next, Prev             int
			Mask                   byte
			Cell                   [2]uint16
			NextBucket, PrevBucket int
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	registrations, nodesSeen := 0, 0
	for _, tc := range cases {
		registrations += len(tc.Registrations)
		nodesSeen += len(tc.After)
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Control != 0x0e3f {
				t.Fatalf("native floating-point control word = %#x, want 0x0e3f", tc.Control)
			}
			var publishedHead int
			if len(tc.FinalList) != 0 {
				publishedHead = tc.FinalList[0]
			}
			if !slices.Equal(tc.MaskPass, [][2]int{{publishedHead, 0}}) {
				t.Fatalf("native mask pass heads = %v, want published %d and pending 0", tc.MaskPass, publishedHead)
			}
			var world Server
			world.Map.Init()
			t.Cleanup(world.Map.Free)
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
			nodes := make([]*Waypoint, len(tc.Nodes)+1)
			ordinals := map[*Waypoint]int{nil: 0}
			for i := range tc.Nodes {
				waypoint, release := alloc.New(Waypoint{})
				t.Cleanup(release)
				nodes[i+1] = waypoint
				ordinals[waypoint] = i + 1
			}
			for i, input := range tc.Nodes {
				waypoint := nodes[i+1]
				waypoint.Index, waypoint.Flags, waypoint.LinkFlags = input.Index, input.Flags, input.Mask
				waypoint.WorldPosition = types.Ptf(math.Float32frombits(input.Words[0]), math.Float32frombits(input.Words[1]))
				waypoint.WpPrev = nodes[input.Prev]
				waypoint.BucketColumn, waypoint.BucketRow = input.Cell[0], input.Cell[1]
				waypoint.BucketNext, waypoint.BucketPrev = nodes[input.NextBucket], nodes[input.PrevBucket]
				waypoint.LinkCount = byte(len(input.Links))
				for slot, link := range input.Links {
					waypoint.Links[slot] = WaypointSub{Waypoint: nodes[link[0]], LinkFlags: byte(link[1])}
				}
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
			world.WPs.Pending = linkList(tc.Pending)
			world.WPs.List = linkList(tc.Published)
			for _, bucket := range tc.BucketHeads {
				world.Map.bucketByPos[bucket[0]][bucket[1]].Waypoints = nodes[bucket[2]]
			}
			world.PublishPendingWaypoints_5799C0()
			if world.WPs.Pending != nil {
				t.Error("pending head was retained after publication")
			}
			var finalList []int
			for waypoint := world.WPs.List; waypoint != nil; waypoint = waypoint.Next() {
				id, exists := ordinals[waypoint]
				if !exists || len(finalList) >= len(tc.Nodes) {
					t.Fatal("published list has invalid members or a cycle")
				}
				finalList = append(finalList, id)
			}
			if !slices.Equal(finalList, tc.FinalList) {
				t.Errorf("published order = %v, want %v", finalList, tc.FinalList)
			}
			for i, want := range tc.After {
				wp := nodes[i+1]
				if wp.Flags != want.Flags || wp.LinkFlags != want.Mask ||
					wp.WpNext != nodes[want.Next] || wp.WpPrev != nodes[want.Prev] ||
					[2]uint16{wp.BucketColumn, wp.BucketRow} != want.Cell ||
					wp.BucketNext != nodes[want.NextBucket] || wp.BucketPrev != nodes[want.PrevBucket] {
					t.Errorf("waypoint %d flags=%#x mask=%#x list=%d/%d cell=(%d,%d) bucket=%d/%d, want %+v",
						i+1, wp.Flags, wp.LinkFlags, ordinals[wp.WpNext], ordinals[wp.WpPrev],
						wp.BucketColumn, wp.BucketRow, ordinals[wp.BucketNext], ordinals[wp.BucketPrev], want)
				}
			}
			var bucketHeads [][3]int
			for column, rows := range world.Map.bucketByPos {
				for row, bucket := range rows {
					if bucket.Waypoints != nil {
						bucketHeads = append(bucketHeads, [3]int{column, row, ordinals[bucket.Waypoints]})
					}
				}
			}
			if !slices.Equal(bucketHeads, tc.AfterBucketHeads) {
				t.Errorf("bucket heads = %v, want %v", bucketHeads, tc.AfterBucketHeads)
			}
		})
	}
	if len(cases) != 6 || registrations != 7 || nodesSeen != 16 {
		t.Fatalf("capture coverage = %d cases, %d register calls, %d waypoints", len(cases), registrations, nodesSeen)
	}
}
