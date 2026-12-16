package server

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestFindNearestVisibleWaypoint518460KeepsOriginalTie(t *testing.T) {
	s := newDirectedVisionMap(t)
	first := &Waypoint{WorldPosition: types.Ptf(342, 343), Flags: WaypointFlagEnabled, LinkFlags: 1, LinkCount: 1}
	second := &Waypoint{WorldPosition: types.Ptf(343, 342), Flags: WaypointFlagEnabled, LinkFlags: 1, LinkCount: 1}
	first.Links[0].Waypoint, second.Links[0].Waypoint = second, first
	s.Map.RegisterWaypointInMap_5179B0(first)
	s.Map.RegisterWaypointInMap_5179B0(second)

	// The second registration heads the cell list. Both distances are
	// sqrt(5), whose original stored value is below the retained x87 value.
	got := s.FindNearestVisibleWaypoint_518460(types.Ptf(341, 341), 1, true)
	if got != second {
		t.Fatalf("waypoint = %p, want the head of the cell list %p", got, second)
	}
	if got := math.Float32bits(s.WPs.nearestWaypointDistance_81B184); got != 0x400f1bbc {
		t.Fatalf("stored distance = %#08x, want %#08x", got, uint32(0x400f1bbc))
	}
}

func TestFindNearestVisibleWaypoint518460OptionalLinkScan(t *testing.T) {
	s := newDirectedVisionMap(t)
	waypoint := &Waypoint{WorldPosition: types.Ptf(342, 343), Flags: WaypointFlagEnabled, LinkFlags: 1}
	s.Map.RegisterWaypointInMap_5179B0(waypoint)
	origin := types.Ptf(341, 341)

	if got := s.FindNearestVisibleWaypoint_518460(origin, 1, false); got != waypoint {
		t.Fatalf("waypoint from its own link mask = %p, want %p", got, waypoint)
	}
	if got := s.FindNearestVisibleWaypoint_518460(origin, 1, true); got != nil {
		t.Fatalf("waypoint without eligible destinations = %p, want nil", got)
	}
}
