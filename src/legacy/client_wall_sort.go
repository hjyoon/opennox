package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func Sub_476080(record unsafe.Pointer) int {
	wall := unsafe.Slice((*byte)(record), 7)
	y := 23 * int32(wall[6])
	player := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	if player == nil {
		return int(y + 11)
	}
	x := 23 * int32(wall[5])
	dx, dy := int32(player.PosVec.X)-x, int32(player.PosVec.Y)-y
	var side int32
	switch wall[0] {
	case 0, 3, 11:
		side = 23 * (dx - 22 + dy)
	case 1, 4, 12:
		side = 23 * (dy - dx)
	default:
		return int(y + 11)
	}
	if side < 0 {
		y += 22
	}
	return int(y)
}
