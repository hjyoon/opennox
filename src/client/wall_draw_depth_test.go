package client

import (
	"image"
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestWallDepthForPlayerMatchesPE32_476080(t *testing.T) {
	playerAt := func(x, y int) *Drawable { return &Drawable{WorldPosition: image.Pt(x, y)} }
	for _, test := range []struct {
		name      string
		direction server.WallDir
		player    *Drawable
		want      int32
	}{
		{"no local player uses midpoint", server.WallDirUp, nil, 149},
		{"cross uses midpoint", server.WallDirCross, playerAt(100, 100), 149},
		{"unknown direction uses midpoint", 255, playerAt(100, 100), 149},
		{"up before diagonal", server.WallDirUp, playerAt(100, 100), 160},
		{"up on diagonal", server.WallDirTNorthWest, playerAt(126, 149), 138},
		{"up behind diagonal", server.WallDirWindowUp, playerAt(200, 200), 138},
		{"down before diagonal", server.WallDirTNorthEast, playerAt(126, 148), 160},
		{"down on diagonal", server.WallDirWindowDown, playerAt(126, 149), 138},
		{"down sign after DWORD multiplication", server.WallDirDown, playerAt(115, 138+93_368_855), 160},
	} {
		t.Run(test.name, func(t *testing.T) {
			wall := &server.Wall{GridX: 5, GridY: 6, Direction: byte(test.direction)}
			if got := WallDepthForPlayer_476080(wall, test.player); got != test.want {
				t.Fatalf("wall depth = %d, want %d", got, test.want)
			}
		})
	}
}
