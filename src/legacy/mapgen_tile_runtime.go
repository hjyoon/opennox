package legacy

import "github.com/opennox/opennox/v1/common/memmap"

type mapgenTileEmissionAccess struct {
	fix          func(*mapgenWorldPoint, *mapgenWorldPoint)
	paint        func(*mapgenWorldPoint) bool
	rebuildWalls func() bool
	rebuild      func(*mapgenWorldPoint) bool
}

func mapgenEmitTile(position *mapgenWorldPoint, tileID uint32, access mapgenTileEmissionAccess) bool {
	if position == nil {
		return false
	}
	if tileID == 255 {
		return true
	}
	var fixed mapgenWorldPoint
	access.fix(position, &fixed)
	if !access.paint(&fixed) {
		return false
	}
	return !access.rebuildWalls() || access.rebuild(&fixed)
}

func placeMapgenTile(position *mapgenWorldPoint) int32 {
	if position == nil {
		return 0
	}
	tileID := memmap.Uint32(mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
	return int32(bool2int(mapgenEmitTile(position, tileID, mapgenTileEmissionAccess{
		fix: func(input, output *mapgenWorldPoint) {
			mapgenFixWorldCoords(input, output)
		},
		paint: func(point *mapgenWorldPoint) bool {
			return paintMapgenTile(point) != 0
		},
		rebuildWalls: func() bool { return legacyWords.mapgenWallRebuildMode_97CB78 == 1 },
		rebuild: func(point *mapgenWorldPoint) bool {
			return rebuildMapgenWallsAt(point)
		},
	})))
}
func mapgenTileFillOffset(value float32, delta float64) float32 {
	return storeFloat32TowardZero(addFloat64TowardZero(float64(value), delta))
}

func mapgenFillTileRectangle(origin *mapgenWorldPoint, columns, rows int32, place func(*mapgenWorldPoint) uintptr) uintptr {
	if origin == nil {
		return 0
	}
	result := uintptr(int64(rows))
	if columns <= 0 || rows <= 0 {
		return result
	}
	point := mapgenWorldPoint{y: mapgenTileFillOffset(origin.y, mapgenCellSize/2)}
	for row := int32(0); row < rows; row++ {
		point.x = mapgenTileFillOffset(origin.x, mapgenCellSize/2)
		for col := int32(0); col < columns; col++ {
			result = place(&point)
			point.x = mapgenTileFillOffset(point.x, mapgenCellSize)
		}
		point.y = mapgenTileFillOffset(point.y, mapgenCellSize)
	}
	return result
}

func mapgenFillTileColumn(origin *mapgenWorldPoint, rows int32, place func(*mapgenWorldPoint) uintptr) uintptr {
	if origin == nil || rows <= 0 {
		return 0
	}
	point := mapgenWorldPoint{
		x: mapgenTileFillOffset(origin.x, mapgenCellSize/2),
		y: mapgenTileFillOffset(origin.y, mapgenCellSize/2),
	}
	var result uintptr
	for i := int32(0); i < rows; i++ {
		result = place(&point)
		point.y = mapgenTileFillOffset(point.y, mapgenCellSize)
	}
	return result
}

func mapgenPlaceFillTile(position *mapgenWorldPoint) uintptr {
	return uintptr(placeMapgenTile(position))
}
