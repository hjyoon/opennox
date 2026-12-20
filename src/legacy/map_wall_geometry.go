package legacy

import (
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

const (
	mapWallWorldSize                  = wall.GridStep * server.WallGridSize
	mapWallMinIntegralPosition_5834C8 = 58 // The original binary32 limit is 57.5.
)

// mapWallRegionContains_427F30 tests a world point against the selected map region.
// GAME.EXE PE32 file offset 0x27F30.
func mapWallRegionContains_427F30(worldX, worldY int32, corners *ntype.MapRegionCorners) bool {
	if worldX < mapWallMinIntegralPosition_5834C8 || worldY < mapWallMinIntegralPosition_5834C8 ||
		worldX > mapWallWorldSize || worldY > mapWallWorldSize {
		return false
	}
	column, row := worldX/wall.GridStep, worldY/wall.GridStep
	topColumn, topRow := corners.North.X/wall.GridStep, corners.North.Y/wall.GridStep
	leftColumn, leftRow := corners.West.X/wall.GridStep, corners.West.Y/wall.GridStep
	rightColumn, rightRow := corners.East.X/wall.GridStep, corners.East.Y/wall.GridStep
	bottomRow := corners.South.Y / wall.GridStep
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

// orderMapRegionCorners_4D3C80 uses signed comparisons on every coordinate.
// A tie retains the original candidate for that direction.
func orderMapRegionCorners_4D3C80(corners *ntype.MapRegionCorners) {
	north, west, east, south := corners.North, corners.West, corners.East, corners.South
	for _, corner := range [...]ntype.Point32{corners.North, corners.West, corners.East, corners.South} {
		if corner.Y < north.Y {
			north = corner
		}
		if corner.X < west.X {
			west = corner
		}
		if corner.X > east.X {
			east = corner
		}
		if corner.Y > south.Y {
			south = corner
		}
	}
	*corners = ntype.MapRegionCorners{North: north, West: west, East: east, South: south}
}

// MapRegionBoundsForCorners_428170 keeps the original signed coordinate
// comparisons and the separate minimum and maximum clamps.
func MapRegionBoundsForCorners_428170(corners *ntype.MapRegionCorners) ntype.MapRegionBounds {
	return ntype.MapRegionBounds{
		Min: ntype.Point32{
			X: max(0, min(corners.West.X, corners.East.X)),
			Y: max(0, min(corners.North.Y, corners.South.Y)),
		},
		Max: ntype.Point32{
			X: min(mapWallWorldSize-1, max(corners.West.X, corners.East.X)),
			Y: min(mapWallWorldSize-1, max(corners.North.Y, corners.South.Y)),
		},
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
