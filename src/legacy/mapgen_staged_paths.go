package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/server"
)

func placeMapgenStagedWalls(deltaX, deltaY int32) int32 {
	for node := mapStaging.wallHead; node != nil; node = node.next {
		source := node.wall
		// Both operands remain signed DWORDs before truncating division.
		x := (deltaX + 23*int32(source.GridX)) / 23
		y := (deltaY + 23*int32(source.GridY)) / 23
		walls := &GetServer().S().Walls
		grid := image.Pt(int(x), int(y))
		wall := walls.GetWallAtGrid(grid)
		if wall != nil {
			if mapArchive.mergeWalls != 0 {
				wall.Direction = WallMergeDirections(wall.Direction, source.Direction)
			} else {
				wall.Direction = source.Direction
			}
		} else {
			wall = walls.CreateAtGrid(grid)
			if wall == nil {
				return 0
			}
			wall.Direction = source.Direction
		}
		wall.TileIndex, wall.Variation, wall.Health = source.TileIndex, source.Variation, source.Health
		if source.WallFlags&0x80 != 0 {
			wall.WallFlags |= 0x80
		}
		if wall.Variation >= walls.DefByInd(int(wall.TileIndex)).Variations(int(wall.Direction), 0) {
			wall.Variation = 0
		}
		if wall.WallFlags&0x04 != 0 {
			secretWallRemoveNative4107A0(wall.ServerAttachment)
			wall.WallFlags &^= 0x04
			wall.ServerAttachment = nil
		}
		if source.WallFlags&0x04 != 0 {
			secret := (*server.SecretWall)(source.ServerAttachment)
			if secret != nil {
				secret.Wall = wall
				wall.AttachSecret(secret, source.ReplicationID)
			}
			secretWallBlockNative410760(secret)
			source.ServerAttachment = nil
		}
		if source.WallFlags&0x08 != 0 && wall.WallFlags&0x08 == 0 {
			wall.WallFlags |= 0x08
			walls.AddBreakable(wall)
		}
		if source.WallFlags&0x40 != 0 {
			wall.WallFlags |= 0x40
		}
	}
	return 1
}

func mapgenPlaceStagedWaypoints504560(head *mapStagedWaypoint, deltaX, deltaY int32, stage func(*server.Waypoint)) int32 {
	delta := mapgenStagedTranslation(deltaX, deltaY)
	for node := head; node != nil; node = node.next {
		waypoint := node.waypoint
		translateMapgenStagedPosition(&waypoint.WorldPosition, delta)
		stage(waypoint)
	}
	return 1
}

func placeMapgenStagedWaypoints(deltaX, deltaY int32) int32 {
	return mapgenPlaceStagedWaypoints504560(mapStaging.waypointHead, deltaX, deltaY, func(waypoint *server.Waypoint) {
		GetServer().S().StageWaypoint_579E90(waypoint)
	})
}
