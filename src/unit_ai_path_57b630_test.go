package opennox

import (
	"fmt"
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/prand"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/wall"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestAIPathWall57B630DoorAndWindowBoundaries(t *testing.T) {
	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Close)
	require.NotZero(t, s.Walls.Init())
	t.Cleanup(s.Walls.Free)
	pos := image.Pt(12, 12)
	tile := s.Walls.CreateAtGrid(pos)
	require.NotNil(t, tile)
	creature := &server.Object{ObjClass: object.ClassMonster}
	t.Run("window and secret wall", func(t *testing.T) {
		tile.Direction = 3
		tile.WallFlags = wall.FlagWindow
		require.Equal(t, int8(3), s.pathBlockingWallDirection_57B630(creature, pos.X, pos.Y))
		creature.ObjFlags = object.FlagAirborne
		require.Equal(t, int8(-1), s.pathBlockingWallDirection_57B630(creature, pos.X, pos.Y))
		creature.ObjFlags = 0

		tile.WallFlags = wall.FlagSecret
		require.Equal(t, int8(-1), s.pathBlockingWallDirection_57B630(creature, pos.X, pos.Y))
		secret := &server.SecretWall{SlideProgress: server.SecretWallBlockingProgress}
		tile.AttachSecret(secret, 0)
		require.Equal(t, int8(3), s.pathBlockingWallDirection_57B630(creature, pos.X, pos.Y))
		secret.SlideProgress++
		require.Equal(t, int8(-1), s.pathBlockingWallDirection_57B630(creature, pos.X, pos.Y))
		secret.SlideProgress = 0
		secret.Flags = server.SecretWallFlagOpensOnTouch
		require.Equal(t, int8(-1), s.pathBlockingWallDirection_57B630(creature, pos.X, pos.Y))
	})

	update := &server.DoorUpdateData{}
	door := &server.Object{ObjClass: object.ClassDoor, UpdateData: unsafe.Pointer(update)}
	tile.WallFlags = 0
	tile.AttachDoor(door)

	for i, direction := range []int8{1, -1, 0, -1, 1, -1, 0, -1} {
		angle := int32(i * 4)
		t.Run(fmt.Sprintf("angle_%d", angle), func(t *testing.T) {
			// The game loads the direction table during startup. Seed just
			// this vector since the test constructs a bare server.
			offset := client.DoorDirectionVectorsOffset_5B6E58 + 8*uintptr(angle)
			dx := memmap.PtrInt32(0x587000, offset)
			dy := memmap.PtrInt32(0x587000, offset+4)
			oldX, oldY := *dx, *dy
			t.Cleanup(func() { *dx, *dy = oldX, oldY })
			vector := server.DoorSize(byte(angle))
			*dx, *dy = int32(vector.X), int32(vector.Y)

			update.CurrentDirection, update.TargetDirection = angle, angle
			update.LockCode = 1
			door.ObjOwner = nil
			s.Rand.Logic.Reset(93)
			require.Equal(t, direction, s.pathBlockingWallDirection_57B630(creature, pos.X, pos.Y))
			require.Equal(t, 93, s.Rand.Logic.Index())

			// The scaled DWORD index at 0057B69A wraps to the same vector.
			for _, offset := range []uint32{0x20000000, 0x80000000, 0xc0000000} {
				aliased := int32(uint32(angle) + offset)
				update.CurrentDirection, update.TargetDirection = aliased, aliased
				require.Equal(t, direction, s.pathBlockingWallDirection_57B630(creature, pos.X, pos.Y), "direction %#x", uint32(aliased))
				require.Equal(t, 93, s.Rand.Logic.Index())
			}
			update.CurrentDirection, update.TargetDirection = angle, angle

			update.LockCode = 0
			require.Equal(t, int8(-1), s.pathBlockingWallDirection_57B630(creature, pos.X, pos.Y))
			door.ObjOwner = creature
			for _, seed := range []int{0, 1, 2, 3} {
				random := prand.New(seed)
				want := int8(-1)
				if direction != -1 && random.IntClamp(0, 100) >= 50 {
					want = direction
				}
				s.Rand.Logic.Reset(seed)
				require.Equal(t, want, s.pathBlockingWallDirection_57B630(creature, pos.X, pos.Y), "seed %d", seed)
				require.Equal(t, random.Index(), s.Rand.Logic.Index(), "seed %d", seed)
			}

			update.TargetDirection++
			s.Rand.Logic.Reset(93)
			require.Equal(t, int8(-1), s.pathBlockingWallDirection_57B630(creature, pos.X, pos.Y))
			require.Equal(t, 93, s.Rand.Logic.Index())
		})
	}
}
