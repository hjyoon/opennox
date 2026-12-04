//go:build !server

package opennox

import (
	"image"
	"testing"

	"github.com/opennox/opennox/v1/legacy"
)

func TestClipWallSegment(t *testing.T) {
	c := new(Client)
	c.tiles.sightScanlineCrossingCounts_956A00[4] = 2
	c.tiles.sightScanlineCrossings_957820[4].crossings = [32]int{10, 20}
	var cli legacy.Client = c
	for _, tc := range []struct {
		from, to    image.Point
		left, right int
		visible     bool
	}{
		{image.Pt(1, 4), image.Pt(24, 4), 10, 20, true},
		{image.Pt(24, 4), image.Pt(1, 4), 10, 20, true},
		{image.Pt(24, 4), image.Pt(25, 4), 0, 0, true},
		{image.Pt(1, 5), image.Pt(24, 5), 0, 640, false},
	} {
		if l, r, ok := cli.ClipWallSegment(tc.from, tc.to, 0, 640); l != tc.left || r != tc.right || ok != tc.visible {
			t.Errorf("segment %v–%v = (%d, %d, %t), want (%d, %d, %t)", tc.from, tc.to, l, r, ok, tc.left, tc.right, tc.visible)
		}
	}
}
