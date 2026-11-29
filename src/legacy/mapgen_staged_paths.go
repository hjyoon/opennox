package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/server"
)

func placeMapgenStagedWalls(deltaX, deltaY int32) int32 {
	for node := mapStaging.wallHead; node != nil; node = node.next {
		source := node.wall
		// Both operands remain signed DWORDs before truncating division.
		x := (deltaX + 23*int32(source.X5)) / 23
		y := (deltaY + 23*int32(source.Y6)) / 23
		walls := &GetServer().S().Walls
		grid := image.Pt(int(x), int(y))
		wall := walls.GetWallAtGrid(grid)
		if wall != nil {
			if mapArchive.mergeWalls != 0 {
				wall.Dir0 = WallMergeDirections(wall.Dir0, source.Dir0)
			} else {
				wall.Dir0 = source.Dir0
			}
		} else {
			wall = walls.CreateAtGrid(grid)
			if wall == nil {
				return 0
			}
			wall.Dir0 = source.Dir0
		}
		wall.Tile1, wall.Field2, wall.Health7 = source.Tile1, source.Field2, source.Health7
		if source.Flags4&0x80 != 0 {
			wall.Flags4 |= 0x80
		}
		if wall.Field2 >= walls.DefByInd(int(wall.Tile1)).Variations(int(wall.Dir0), 0) {
			wall.Field2 = 0
		}
		if wall.Flags4&0x04 != 0 {
			secretWallRemoveNative4107A0(wall.Data)
			wall.Flags4 &^= 0x04
			wall.Data = nil
		}
		if source.Flags4&0x04 != 0 {
			secret := (*server.SecretWall)(source.Data)
			if secret != nil {
				secret.Wall = wall
				wall.AttachSecret(secret, source.Field10)
			}
			secretWallBlockNative410760(secret)
			source.Data = nil
		}
		if source.Flags4&0x08 != 0 && wall.Flags4&0x08 == 0 {
			wall.Flags4 |= 0x08
			walls.AddBreakable(wall)
		}
		if source.Flags4&0x40 != 0 {
			wall.Flags4 |= 0x40
		}
	}
	return 1
}

func placeMapgenStagedWaypoints(deltaX, deltaY int32) int32 {
	x, y := float32(deltaX), float32(deltaY)
	for node := mapStaging.waypointHead; node != nil; node = node.next {
		node.waypoint.PosVec.X += x
		node.waypoint.PosVec.Y += y
		GetServer().S().Sub_579E90(node.waypoint)
	}
	return 1
}
