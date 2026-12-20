package server

import (
	"encoding/json"
	"os"
	"testing"
)

func TestMapWaypointLinkResolutionAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00579CA0 and 00579D20 ran against complete published and
	// pending lists. The fixture uses link ordinals to represent PE32 addresses.
	data, err := os.ReadFile("testdata/waypoint_link_resolution_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name      string
		Generated bool
		Success   int32
		Published []uint32
		Lookups   []uint32
		Input     []struct {
			Index, OriginalIndex uint32
			Targets              []uint32
			Existing             [32][2]int
		}
		Output []struct {
			Index, OriginalIndex uint32
			Count                byte
			Links                [32][2]int
			PendingIndices       [32]uint32
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	lookups, slots := 0, 0
	for _, tc := range cases {
		lookups += len(tc.Lookups)
		slots += 32 * len(tc.Output)
		t.Run(tc.Name, func(t *testing.T) {
			if len(tc.Input) != len(tc.Output) {
				t.Fatal("original pending list length changed")
			}
			var points serverWaypoints
			pending, published := make([]Waypoint, len(tc.Input)), make([]Waypoint, len(tc.Published))
			addresses := make([]*Waypoint, 1, 1+len(pending)+len(published))
			for i := range pending {
				addresses = append(addresses, &pending[i])
			}
			for i, index := range tc.Published {
				published[i].Index = index
				addresses = append(addresses, &published[i])
			}
			if len(published) != 0 {
				points.List = &published[0]
				for i := range published[:len(published)-1] {
					published[i].WpNext = &published[i+1]
				}
			}
			if len(pending) != 0 {
				points.Pending = &pending[0]
				for i := range pending[:len(pending)-1] {
					pending[i].WpNext = &pending[i+1]
				}
			}
			for i, input := range tc.Input {
				wp := &pending[i]
				wp.Index, wp.OriginalIndex = input.Index, input.OriginalIndex
				wp.LinkCount = byte(len(input.Targets))
				for slot, existing := range input.Existing {
					wp.Links[slot] = WaypointSub{Waypoint: addresses[existing[0]], LinkFlags: byte(existing[1])}
					wp.PendingLinkIndices[slot] = 0x90000000 + uint32(slot)
				}
				copy(wp.PendingLinkIndices[:], input.Targets)
			}
			beforePublished, beforePending := points.List, points.Pending
			if tc.Generated {
				if got := points.RenumberAndLinkPendingWaypoints_579D20(); got != tc.Success {
					t.Errorf("generated waypoint link resolution returned %d, want %d", got, tc.Success)
				}
			} else if got := points.ResolvePendingWaypointLinks_579CA0(); got != tc.Success {
				t.Errorf("link resolution returned %d, want %d", got, tc.Success)
			}
			if points.List != beforePublished || points.Pending != beforePending {
				t.Error("waypoint list head changed during link resolution")
			}
			for i, index := range tc.Published {
				if published[i].Index != index {
					t.Errorf("published waypoint %d has new index %#x, want %#x", i, published[i].Index, index)
				}
			}
			for i, want := range tc.Output {
				wp := &pending[i]
				if wp.Index != want.Index || wp.OriginalIndex != want.OriginalIndex || wp.LinkCount != want.Count {
					t.Errorf("pending waypoint %d identity and count = %#x, %#x, %d, want %#x, %#x, %d",
						i, wp.Index, wp.OriginalIndex, wp.LinkCount, want.Index, want.OriginalIndex, want.Count)
				}
				for slot, link := range want.Links {
					if got := wp.Links[slot]; got.Waypoint != addresses[link[0]] || got.LinkFlags != byte(link[1]) {
						t.Errorf("pending waypoint %d slot %d points to %p with mask %#x, want %p with mask %#x",
							i, slot, got.Waypoint, got.LinkFlags, addresses[link[0]], link[1])
					}
				}
				if wp.PendingLinkIndices != want.PendingIndices {
					t.Errorf("pending waypoint %d has updated saved link indices", i)
				}
			}
		})
	}
	if len(cases) != 13 || lookups != 59 || slots != 864 {
		t.Fatalf("capture coverage = %d cases, %d original lookups, %d link slots", len(cases), lookups, slots)
	}
}
