package server

import (
	"image"

	"github.com/opennox/libs/wall"
)

const (
	wallDirectionRequireLock      = 0x08 // 0057B552 checks the lock and the active key holder.
	wallDirectionIncludeDoors     = 0x10 // 0057B540 enables door direction checks.
	WallDirectionIncludeWindows   = 0x40 // 0057B5FA enables directions for windows.
	wallDirectionIncludeOpenDoors = 0x80 // 0057B58A permits doors with subclass bit 2 set.
)

// WallDirectionAt_57B500 returns the wall orientation for sight, collision
// and pathfinding. GAME.EXE 0057B500, PE32 file offset 0x17B500.
func (s *Server) WallDirectionAt_57B500(pos image.Point, flags byte) int8 {
	tile := s.Walls.GetWallAtGridIncludingDoors_4105E0(pos)
	if tile == nil {
		return -1
	}
	if !tile.WallFlags.Has(wall.FlagDoor) {
		if flags&WallDirectionIncludeWindows == 0 && tile.WallFlags.Has(wall.FlagWindow) {
			return -1
		}
		if secret := tile.Secret(); secret != nil && secret.SlideProgress > SecretWallBlockingProgress {
			return -1
		}
		return int8(tile.Direction)
	}
	if flags&wallDirectionIncludeDoors == 0 {
		return -1
	}
	door := tile.Door()
	if door == nil {
		return -1
	}
	update := door.UpdateDataDoor()
	if flags&wallDirectionRequireLock != 0 {
		if update.LockCode == 0 {
			return -1
		}
		if s.Doors.keyHolderSet && s.DoorCheckKey(s.Doors.keyHolder, door) != nil {
			s.Doors.keyHolderSet = false
			return -1
		}
	}
	if flags&wallDirectionIncludeOpenDoors == 0 && door.SubClass().Has(0x4) {
		return -1
	}

	direction := update.CurrentDirection
	if direction != update.TargetDirection {
		return -1
	}
	offset := DoorSize(byte(direction))
	if offset.X == 0 || offset.Y == 0 {
		return -1
	}
	if (offset.X < 0) == (offset.Y < 0) {
		return 1
	}
	return 0
}
