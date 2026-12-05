package legacy

import (
	"unsafe"

	"github.com/opennox/libs/common"

	"github.com/opennox/opennox/v1/common/memmap"
)

func WallDepthForPlayer_476080(record unsafe.Pointer) int {
	wall := unsafe.Slice((*byte)(record), 7)
	tileY := common.GridStep * int32(wall[6]) // PE32 +0x06. Grid row.
	player := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	if player == nil {
		return int(tileY + common.GridStep/2)
	}
	tileX := common.GridStep * int32(wall[5]) // PE32 +0x05. Grid column.
	dx, dy := int32(player.PosVec.X)-tileX, int32(player.PosVec.Y)-tileY
	direction := wall[0] // PE32 +0x00. Orientation selects the wall diagonal.
	var side int32
	switch direction {
	case 0, 3, 11:
		side = common.GridStep * (dx - (common.GridStep - 1) + dy)
	case 1, 4, 12:
		side = common.GridStep * (dy - dx)
	default:
		return int(tileY + common.GridStep/2)
	}
	if side < 0 {
		tileY += common.GridStep - 1
	}
	return int(tileY)
}
