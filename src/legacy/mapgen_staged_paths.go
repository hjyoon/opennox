package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/server"
)

type mapgenStagedWallServices struct {
	find, create   func(image.Point) *server.Wall
	mergeDirection func(byte, byte) byte
	variationCount func(tile, direction byte) byte
	removeSecret   func(*server.SecretWall)
	addSecret      func(*server.SecretWall)
	addBreakable   func(*server.Wall)
}

func mapgenPlaceStagedWalls504330(head *mapStagedWall, deltaX, deltaY int32, mergeWalls *uint32, services mapgenStagedWallServices) int32 {
	for node := head; node != nil; node = node.Next {
		if node.Wall.TileIndex >= server.WallDefinitionSlotCount {
			return 0
		}
		// Both operands remain signed DWORDs before truncating division.
		x := (deltaX + wall.GridStep*int32(node.Wall.GridX)) / wall.GridStep
		y := (deltaY + wall.GridStep*int32(node.Wall.GridY)) / wall.GridStep
		grid := image.Pt(int(x), int(y))
		destination := services.find(grid)
		// GAME.EXE rereads the staged wall after lookup, creation and callbacks.
		if destination != nil {
			direction := node.Wall.Direction
			if *mergeWalls != 0 {
				direction = services.mergeDirection(destination.Direction, direction)
			}
			destination.Direction = direction
		} else {
			destination = services.create(grid)
			if destination == nil {
				return 0
			}
			destination.Direction = node.Wall.Direction
		}
		tile := node.Wall.TileIndex
		if tile >= server.WallDefinitionSlotCount {
			return 0
		}
		destination.TileIndex = tile
		destination.Variation = node.Wall.Variation
		destination.Health = node.Wall.Health
		if node.Wall.WallFlags.Has(wall.Flag8) {
			destination.WallFlags |= wall.Flag8
		}
		if limit := services.variationCount(destination.TileIndex, destination.Direction); destination.Variation >= limit {
			destination.Variation = 0
		}
		if destination.WallFlags.Has(wall.FlagSecret) {
			services.removeSecret(destination.Secret())
			destination.WallFlags &^= wall.FlagSecret
			destination.ServerAttachment = nil
		}
		if source := node.Wall; source.WallFlags.Has(wall.FlagSecret) {
			secret := source.Secret()
			if secret != nil {
				secret.Wall = destination
				destination.AttachSecret(secret, source.ReplicationID)
			}
			services.addSecret(secret)
			source.ServerAttachment = nil
		}
		if node.Wall.WallFlags.Has(wall.FlagBreakable) && !destination.WallFlags.Has(wall.FlagBreakable) {
			destination.WallFlags |= wall.FlagBreakable
			services.addBreakable(destination)
		}
		if node.Wall.WallFlags.Has(wall.FlagWindow) {
			destination.WallFlags |= wall.FlagWindow
		}
	}
	return 1
}

func placeMapgenStagedWalls(deltaX, deltaY int32, world *server.Server) int32 {
	head := *stagedWallHeadInWorld(world)
	if head == nil {
		return 1
	}
	walls := &mapWallSectionWorld(world).Walls
	services := mapgenStagedWallServices{
		find:           walls.GetWallAtGrid,
		create:         walls.CreateAtGrid,
		mergeDirection: WallMergeDirections,
		variationCount: func(tile, direction byte) byte {
			return walls.DefinitionSlot_410D40(int(tile)).Variations(int(direction), 0)
		},
		addBreakable: walls.AddBreakable,
	}
	if world == nil {
		services.removeSecret = func(secret *server.SecretWall) { secretWallRemoveNative4107A0(unsafe.Pointer(secret)) }
		services.addSecret = func(secret *server.SecretWall) { secretWallBlockNative410760(secret) }
	} else {
		services.removeSecret = walls.RemoveSecret_4107A0
		services.addSecret = walls.AddSecret_410760
	}
	return mapgenPlaceStagedWalls504330(head, deltaX, deltaY, &mapgenWallBrushStateInWorld(world).MergeWalls, services)
}

func mapgenPlaceStagedWaypoints504560(head *mapStagedWaypoint, deltaX, deltaY int32, stage func(*server.Waypoint)) int32 {
	delta := mapgenStagedTranslation(deltaX, deltaY)
	for node := head; node != nil; node = node.Next {
		waypoint := node.Waypoint
		translateMapgenStagedPosition(&waypoint.WorldPosition, delta)
		stage(waypoint)
	}
	return 1
}

func placeMapgenStagedWaypoints(deltaX, deltaY int32) int32 {
	return placeMapgenStagedWaypointsInWorld_504560(deltaX, deltaY, nil)
}

func placeMapgenStagedWaypointsInWorld_504560(deltaX, deltaY int32, world *server.Server) int32 {
	return mapgenPlaceStagedWaypoints504560(*stagedWaypointHeadInWorld(world), deltaX, deltaY, func(waypoint *server.Waypoint) {
		mapgenServerInWorld(world).StageWaypoint_579E90(waypoint)
	})
}
