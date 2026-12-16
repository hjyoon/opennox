package server

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestTurnPixieToward53CF90OriginalCrossProduct(t *testing.T) {
	cases := []struct {
		name      string
		direction Dir16
		x, y      uint32
		step      int
		want      Dir16
	}{
		{"near-parallel-negative", 2, 0xc2dbc000, 0xc0acbae1, 32, 226},
		{"near-parallel-positive-coordinates", 4, 0x42930000, 0x40e7a6db, 25, 235},
		{"zero", 255, 0, 0, 16, 15},
		{"unordered", 4, 0x7fc00000, 0x3f800000, 16, 244},
		{"signed-word-overflow", 0, 0, 0, 0x8238, 0x8238},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pixie := &Object{NextFacingDirection: tc.direction}
			delta := types.Ptf(math.Float32frombits(tc.x), math.Float32frombits(tc.y))
			TurnPixieToward_53CF90(pixie, delta, tc.step)
			if got := pixie.NextFacingDirection; got != tc.want {
				t.Errorf("facing = %d, want %d", got, tc.want)
			}
		})
	}
}
