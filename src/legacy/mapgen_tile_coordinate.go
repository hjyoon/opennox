package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

type mapgenFloorBrush struct {
	tileID      uint32 // PE32 +0x00.
	tileVariant uint32 // PE32 +0x04. Written by the brush producer.
	anchorMode  uint32 // PE32 +0x08. Nonzero anchors the pattern on its first placement.
	anchorX     int32  // PE32 +0x0C.
	anchorY     int32  // PE32 +0x10.
	anchorLayer uint8  // PE32 +0x14. Zero until the first placement.
	_           [3]byte
	edgeID      uint32 // PE32 +0x18.
	edgeVariant uint32 // PE32 +0x1C. A selector when the brush merges edges.
}

var (
	_ [32]byte = [unsafe.Sizeof(mapgenFloorBrush{})]byte{}
	_ [20]byte = [unsafe.Offsetof(mapgenFloorBrush{}.anchorLayer)]byte{}
	_ [24]byte = [unsafe.Offsetof(mapgenFloorBrush{}.edgeID)]byte{}
	_ [28]byte = [unsafe.Offsetof(mapgenFloorBrush{}.edgeVariant)]byte{}
)

// GAME.EXE 0051D94F, 0054380E, and 00544384 spill only Y before
// its remainder. Both cell indices use the wider values.
func mapgenTileGridPosition(x, y float64) (col, row, dx, dy int32) {
	const (
		halfTile = 11.5
		cellSize = 46
		scale    = mapgenWallCoordinateScale / 2
	)
	x = addX87Float32Memory(x, halfTile)
	y = addX87Float32Memory(y, halfTile)
	col = x87TruncQwordLow(mulX87Float32Memory(x, scale))
	row = x87TruncQwordLow(mulX87Float32Memory(y, scale))
	dx = x87TruncQwordLow(x) % cellSize
	dy = x87TruncQwordLow(loadX87Float32(storeFloat32TowardZero(y))) % cellSize
	return col, row, dx, dy
}

func mapgenReadTileCoordinate(position *mapgenWorldPoint, tileID, variation uint32,
	place func(int32, int32, int32, int32, *mapgenFloorBrush) int32) int32 {
	if position == nil {
		return 0
	}
	cellX, cellY, dx, dy := mapgenTileGridPosition(loadX87Float32(position.x), loadX87Float32(position.y))
	if tileID == 255 {
		return place(cellX, cellY, dx, dy, nil)
	}
	brush := mapgenFloorBrush{tileID: tileID, tileVariant: variation, anchorX: -1, anchorY: -1, edgeID: emptyFloorPaintIndex}
	return place(cellX, cellY, dx, dy, &brush)
}

func mapgenApplyTileQuarter(x, y, dx, dy int32, brush *mapgenFloorBrush,
	apply func(int32, int32, *mapgenFloorBrush, int32) int32) int32 {
	if x-1 <= 0 || x >= 127 || y-1 <= 0 || y >= 127 {
		return 0
	}
	above := 46-dx <= dy
	if dx <= dy {
		if above {
			return apply(x, y, brush, 2)
		}
		return apply(x-1, y, brush, 1)
	}
	if above {
		return apply(x, y, brush, 1)
	}
	return apply(x, y-1, brush, 2)
}

func mapgenPlaceTileQuarter(x, y, dx, dy int32, brush *mapgenFloorBrush) int32 {
	return mapgenPlaceTileQuarterInWorld(activeFloorWorld(), x, y, dx, dy, brush)
}

func mapgenPlaceTileQuarterInWorld(world *server.Server, x, y, dx, dy int32, brush *mapgenFloorBrush) int32 {
	// Reject invalid grid inputs before the native row lookup.
	if x < 2 || y < 2 {
		return 0
	}
	return mapgenApplyTileQuarter(x, y, dx, dy, brush, func(x, y int32, brush *mapgenFloorBrush, layer int32) int32 {
		return applyMapgenFloorBrushInWorld_51DA70(x, y, brush, layer, 0, world)
	})
}

func paintMapgenTile(position *mapgenWorldPoint) int32 {
	return paintMapgenTileInWorld(activeFloorWorld(), position)
}

func paintMapgenTileInWorld(world *server.Server, position *mapgenWorldPoint) int32 {
	state := mapgenTileState_97CB60()
	tileID, variation := state.selectedTile, state.selectedVariant
	return mapgenReadTileCoordinate(position, tileID, variation, func(x, y, dx, dy int32, brush *mapgenFloorBrush) int32 {
		return mapgenPlaceTileQuarterInWorld(world, x, y, dx, dy, brush)
	})
}
