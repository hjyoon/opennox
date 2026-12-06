package legacy

import (
	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/common/memmap"

	"github.com/opennox/opennox/v1/server"
)

const (
	mapWallWorldSize                  = wall.GridStep * server.WallGridSize
	mapWallMinIntegralPosition_5834C8 = 58 // The original binary32 limit is 57.5.
)

// mapWallRegionContains_427F30 tests a world point against the selected map region.
// GAME.EXE PE32 file offset 0x27F30.
func mapWallRegionContains_427F30(worldX, worldY int32, corners *[8]int32) bool {
	if worldX < mapWallMinIntegralPosition_5834C8 || worldY < mapWallMinIntegralPosition_5834C8 ||
		worldX > mapWallWorldSize || worldY > mapWallWorldSize {
		return false
	}
	column, row := worldX/wall.GridStep, worldY/wall.GridStep
	topColumn, topRow := corners[0]/wall.GridStep, corners[1]/wall.GridStep
	leftColumn, leftRow := corners[2]/wall.GridStep, corners[3]/wall.GridStep
	rightColumn, rightRow := corners[4]/wall.GridStep, corners[5]/wall.GridStep
	bottomRow := corners[7] / wall.GridStep
	if column < leftColumn || column > rightColumn || row < topRow || row > bottomRow {
		return false
	}

	firstColumn := topColumn + topRow - row
	if row > leftRow {
		firstColumn = leftColumn + row - leftRow
	}
	lastColumn := topColumn + row - topRow
	if row > rightRow {
		lastColumn = rightColumn + rightRow - row
	}
	return column >= firstColumn && column <= lastColumn
}

// mapWallRegionBounds_428170 returns min X, min Y, max X and max Y.
// GAME.EXE PE32 file offset 0x28170.
func mapWallRegionBounds_428170(corners *[8]int32) [4]int32 {
	return [4]int32{
		max(0, min(corners[2], corners[4])),
		max(0, min(corners[1], corners[7])),
		min(mapWallWorldSize-1, max(corners[2], corners[4])),
		min(mapWallWorldSize-1, max(corners[1], corners[7])),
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
