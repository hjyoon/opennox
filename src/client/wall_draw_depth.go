package client

import (
	"github.com/opennox/libs/common"

	"github.com/opennox/opennox/v1/server"
)

// WallDepthForPlayer_476080 selects a depth from the wall orientation and
// the side occupied by the local player. GAME.EXE PE32 file offset 0x076080.
func WallDepthForPlayer_476080(wall *server.Wall, localPlayer *Drawable) int32 {
	cellWorldY := common.GridStep * int32(wall.GridY)
	if localPlayer == nil {
		return cellWorldY + common.GridStep/2
	}
	cellWorldX := common.GridStep * int32(wall.GridX)
	playerOffsetX := int32(localPlayer.WorldPosition.X) - cellWorldX
	playerOffsetY := int32(localPlayer.WorldPosition.Y) - cellWorldY
	// GAME.EXE tests the sign after multiplying by the grid step in a DWORD.
	var playerSideOfWall int32
	switch server.WallDir(wall.Direction) {
	case server.WallDirUp, server.WallDirTNorthWest, server.WallDirWindowUp:
		playerSideOfWall = common.GridStep * (playerOffsetX - (common.GridStep - 1) + playerOffsetY)
	case server.WallDirDown, server.WallDirTNorthEast, server.WallDirWindowDown:
		playerSideOfWall = common.GridStep * (playerOffsetY - playerOffsetX)
	default:
		return cellWorldY + common.GridStep/2
	}
	if playerSideOfWall < 0 {
		return cellWorldY + common.GridStep - 1
	}
	return cellWorldY
}
