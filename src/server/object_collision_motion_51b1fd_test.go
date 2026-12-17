package server

import (
	"math"
	"testing"
)

func TestCollisionMotion51B1FD(t *testing.T) {
	// These cases take the original still/moving branches at 0051B364 and 0051B3AA.
	const roundedThreshold = float32(0.01)
	nextAboveThreshold := math.Nextafter32(roundedThreshold, 1)
	cases := []struct {
		name        string
		force       float32
		origin      float32
		destination float32
		moving      bool
	}{
		{name: "positive rounded threshold", force: roundedThreshold},
		{name: "negative rounded threshold", force: -roundedThreshold},
		{name: "next value outside threshold", force: nextAboveThreshold, moving: true},
		{name: "unordered force", force: math.Float32frombits(0x7fc00005), moving: true},
		{name: "displacement spills before comparison", origin: math.SmallestNonzeroFloat32, destination: nextAboveThreshold},
		{name: "equal infinite coordinates", origin: float32(math.Inf(1)), destination: float32(math.Inf(1)), moving: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var obj Object
			obj.MovementForce.X = tc.force
			obj.WorldPosition.X = tc.origin
			obj.NextPosition.X = tc.destination
			if got := obj.HasCollisionMotion_51B1FD(); got != tc.moving {
				t.Fatalf("has collision motion = %t, want %t", got, tc.moving)
			}
		})
	}
}
