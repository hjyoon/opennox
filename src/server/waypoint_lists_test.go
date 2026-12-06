package server

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestWaypointLookupUsesOriginalNameComponents(t *testing.T) {
	var point Waypoint
	waypoints := serverWaypoints{List: &point}
	for _, tc := range []struct {
		stored, query string
		match         bool
	}{
		{"Room:Gate", "room:Gate", true},
		{"Room:Gate", "Room:gate", false},
		{"Gate", "Room:Gate", true},
		{"Room:hall:Gate", "hall:Gate", false},
		{"Room:hall:Gate", "room:hall:Gate", true},
		{"Room:Gate", "Gate\x00suffix", true},
		{"", "", true},
	} {
		point.SetName(tc.stored)
		if got := waypoints.ByID(tc.query) == &point; got != tc.match {
			t.Errorf("%q queried as %q matched=%t, want %t", tc.stored, tc.query, got, tc.match)
		}
	}
}

func TestFindWaypointNear579AD0OriginalDistanceGate(t *testing.T) {
	point := &Waypoint{WorldPosition: types.Ptf(10, 0)}
	waypoints := serverWaypoints{List: point}
	if got := waypoints.FindWaypointNear_579AD0(types.Ptf(0, 0)); got != nil {
		t.Fatal("waypoint exactly ten units away entered the strict radius")
	}
	if got := waypoints.FindWaypointNear_579AD0(types.Ptf(1e-7, 0)); got != point {
		t.Fatal("waypoint just inside the radius was rounded to its boundary")
	}
	point.WorldPosition.X = math.Float32frombits(0x7fc00000)
	if got := waypoints.FindWaypointNear_579AD0(types.Ptf(0, 0)); got != point {
		t.Fatal("unordered x87 comparison did not take the original branch")
	}
}
