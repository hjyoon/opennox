package server

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestSecretWallTimedReturnSoundPosition51B669(t *testing.T) {
	tile := &Wall{TileIndex: 7}
	wall := &SecretWall{
		GridX: 729445, GridY: math.MinInt32, Wall: tile,
		State: SecretWallClosed, Flags: SecretWallFlagAutoReturn | SecretWallFlagDefaultOpen,
		DwellFramesRemaining: 1,
	}
	soundCount := 0
	UpdateSecretWallMotion_51B5D8(wall, SecretWallMotionRuntime51B5D8{
		PlayMotionSound: func(gotTile *Wall, opening bool, pos types.Pointf) {
			soundCount++
			want := [2]uint32{0x4b80000f, 0xceffffff} // Captured at GAME.EXE 0051B740.
			if got := [2]uint32{math.Float32bits(pos.X), math.Float32bits(pos.Y)}; got != want || gotTile != tile || !opening {
				t.Fatalf("timed return sound tile %p opening %t position %08x, want %p true %08x", gotTile, opening, got, tile, want)
			}
		},
		QueueCollisionArea: func(types.Rectf) { t.Fatal("the opening slide starts on the next tick") },
	})
	if wall.State != SecretWallOpening || wall.DwellFramesRemaining != 0 || soundCount != 1 {
		t.Fatalf("timed return state %d timer %d sounds %d", wall.State, wall.DwellFramesRemaining, soundCount)
	}
}

func TestSecretWallMotionBoundsAndDwell51B753(t *testing.T) {
	wall := &SecretWall{
		GridX: 729446, GridY: -729445, State: SecretWallOpening,
		SlideProgress: SecretWallFullyOpenProgress - 1, DwellSeconds: 7,
	}
	areaCount := 0
	UpdateSecretWallMotion_51B5D8(wall, SecretWallMotionRuntime51B5D8{
		FPS: func() uint32 { return 30 },
		QueueCollisionArea: func(area types.Rectf) {
			areaCount++
			got := [4]uint32{math.Float32bits(area.Min.X), math.Float32bits(area.Min.Y), math.Float32bits(area.Max.X), math.Float32bits(area.Max.Y)}
			want := [4]uint32{0x4b800005, 0xcb800018, 0x4b800030, 0xcb7fffdb} // Captured at GAME.EXE 0051B7C7.
			if got != want {
				t.Fatalf("collision bounds %08x, want %08x", got, want)
			}
		},
	})
	if wall.State != SecretWallOpen || wall.SlideProgress != SecretWallFullyOpenProgress || wall.DwellFramesRemaining != 210 || areaCount != 1 {
		t.Fatalf("opening end state %d slide %d dwell %d collision areas %d", wall.State, wall.SlideProgress, wall.DwellFramesRemaining, areaCount)
	}
}

func TestSecretWallSoundCenter548170(t *testing.T) {
	wall := &SecretWall{GridX: 729445, GridY: -729447}
	pos := wall.MotionSoundCenter_548170()
	got := [2]uint32{math.Float32bits(pos.X), math.Float32bits(pos.Y)}
	want := [2]uint32{0x4b80000f, 0xcb80001a} // Captured at GAME.EXE 005481A4.
	if got != want {
		t.Fatalf("contact sound position %08x, want %08x", got, want)
	}
}
