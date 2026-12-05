package legacy

import (
	"unsafe"

	"github.com/opennox/libs/common"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	wallDrawDirectionOffset = 0x00 // GAME.EXE 00476096 reads the PE32 direction byte.
	wallDrawGridXOffset     = 0x05 // GAME.EXE 004760B3 reads the PE32 grid column.
	wallDrawGridYOffset     = 0x06 // GAME.EXE 004760C0 reads the PE32 grid row.
	wallDrawHeaderBytes     = wallDrawGridYOffset + 1
)

// WallDepthForPlayer_476080 chooses the Y used to sort a wall against sprites.
// GAME.EXE PE32 file offset 0x076080.
func WallDepthForPlayer_476080(wallRecord unsafe.Pointer) int {
	wallHeader := unsafe.Slice((*byte)(wallRecord), wallDrawHeaderBytes)
	cellWorldY := common.GridStep * int32(wallHeader[wallDrawGridYOffset])
	localPlayer := AsDrawableP(*memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980))
	if localPlayer == nil {
		return int(cellWorldY + common.GridStep/2)
	}
	cellWorldX := common.GridStep * int32(wallHeader[wallDrawGridXOffset])
	playerOffsetX := int32(localPlayer.WorldPosition.X) - cellWorldX
	playerOffsetY := int32(localPlayer.WorldPosition.Y) - cellWorldY
	var playerSideOfWall int32
	switch server.WallDir(wallHeader[wallDrawDirectionOffset]) {
	case server.WallDirUp, server.WallDirTNorthWest, server.WallDirWindowUp:
		playerSideOfWall = common.GridStep * (playerOffsetX - (common.GridStep - 1) + playerOffsetY)
	case server.WallDirDown, server.WallDirTNorthEast, server.WallDirWindowDown:
		playerSideOfWall = common.GridStep * (playerOffsetY - playerOffsetX)
	default:
		return int(cellWorldY + common.GridStep/2)
	}
	if playerSideOfWall < 0 {
		cellWorldY += common.GridStep - 1
	}
	return int(cellWorldY)
}
