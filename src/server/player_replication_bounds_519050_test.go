package server

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestReplicationViewBounds519050OriginalSpills(t *testing.T) {
	player := &Player{ViewportHalfWidth: 320, ViewportHalfHeight: 315}
	center := math.Float32frombits(0x3e0a43b9)
	player.SetViewCenter(types.Ptf(center, -center))
	tests := []struct {
		margin float64
		bounds [4]uint32
	}{
		{100, [4]uint32{3285315255, 3285160264, 1137840456, 1137667767}},
		{128, [4]uint32{3286232759, 3286077768, 1138757960, 1138585271}},
	}
	for _, test := range tests {
		bounds := player.ReplicationViewBounds_519050(test.margin)
		got := [4]uint32{math.Float32bits(bounds.Min.X), math.Float32bits(bounds.Min.Y),
			math.Float32bits(bounds.Max.X), math.Float32bits(bounds.Max.Y)}
		if got != test.bounds {
			t.Fatalf("margin %.0f bounds %08x, want %08x", test.margin, got, test.bounds)
		}
	}
}
