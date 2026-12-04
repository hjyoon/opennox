package legacy

import (
	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/common/memmap"

	"github.com/opennox/opennox/v1/server"
)

const mapWallWorldSize = wall.GridStep * server.WallGridSize

func mapWallRegionContains(x, y int32, region *[8]int32) bool {
	if x < 58 || y < 58 || x > mapWallWorldSize || y > mapWallWorldSize {
		return false
	}
	x, y = x/wall.GridStep, y/wall.GridStep
	topX, topY := region[0]/wall.GridStep, region[1]/wall.GridStep
	leftX, leftY := region[2]/wall.GridStep, region[3]/wall.GridStep
	rightX, rightY := region[4]/wall.GridStep, region[5]/wall.GridStep
	bottomY := region[7] / wall.GridStep
	if x < leftX || x > rightX || y < topY || y > bottomY {
		return false
	}

	left := topX + topY - y
	if y > leftY {
		left = leftX + y - leftY
	}
	right := topX + y - topY
	if y > rightY {
		right = rightX + rightY - y
	}
	return x >= left && x <= right
}

func mapWallRegionBounds(region *[8]int32) [4]int32 {
	return [4]int32{
		max(0, min(region[2], region[4])),
		max(0, min(region[1], region[7])),
		min(mapWallWorldSize-1, max(region[2], region[4])),
		min(mapWallWorldSize-1, max(region[1], region[7])),
	}
}

func WallMergeDirections(firstDirection, secondDirection byte) byte {
	return memmap.Uint8(0x587000, 71276+13*uintptr(firstDirection)+uintptr(secondDirection))
}

func includeWallInMapBounds_42A0F0(wallTile *server.Wall, minX, maxX, minY, maxY *uint32) int32 {
	gridX := int32(wallTile.GridX)
	if gridX < int32(*minX) {
		*minX = uint32(gridX)
	}
	if gridX > int32(*maxX) {
		*maxX = uint32(gridX)
	}
	gridY := int32(wallTile.GridY)
	if gridY < int32(*minY) {
		*minY = uint32(gridY)
	}
	if gridY > int32(*maxY) {
		*maxY = uint32(gridY)
	}
	return gridY
}
