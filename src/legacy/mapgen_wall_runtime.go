package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/common/memmap"
)

const mapgenWallCoordinateScale = 0x1.642c86p-5

func setMapgenWallMergeMode(mode legacyInt32) legacyInt32 {
	if mode != 0 && mode != 1 {
		return 0
	}
	mapArchive.mergeWalls = uint32(mode)
	return 1
}

func selectMapgenWallDirection(direction legacyInt32) legacyInt32 {
	selected := memmap.PtrUint32(0x973F18, 35952)
	if direction < 0 || direction >= 15 {
		*selected = 0
		return 0
	}
	*selected = uint32(direction)
	return 1
}

func mapgenWallGridCell(x, y float32) (int32, int32, bool) {
	col := x87TruncQwordLow(mulFloat64TowardZero(float64(x), mapgenWallCoordinateScale))
	row := x87TruncQwordLow(mulFloat64TowardZero(float64(y), mapgenWallCoordinateScale))
	valid := col >= 0 && col < 256 && row >= 0 && row < 256 && (col+row)&1 == 0
	return col, row, valid
}

func mapgenWalkWallStrip(point [2]float32, count int32, axis int, visit func([2]float32)) {
	for i := int32(0); i < count; i++ {
		visit(point)
		point[axis] = storeFloat32TowardZero(addFloat64TowardZero(float64(point[axis]), mapgenCellSize))
	}
}

func mapgenPlaceWallStrip(pos *mapgenWaypointPoint, count legacyInt32, axis int) legacyInt32 {
	point := [2]float32{float32(pos.field_0), float32(pos.field_4)}
	result := selectMapgenWallDirection(legacyInt32(axis))
	if axis == 0 {
		result = count
	}
	mapgenWalkWallStrip(point, int32(count), axis, func(at [2]float32) {
		point := mapgenWaypointPoint{field_0: mapgenDecorFloat(at[0]), field_4: mapgenDecorFloat(at[1])}
		result = placeMapgenWall(&point.field_0)
	})
	return result
}

func mapgenRemoveWallStrip(pos *mapgenWaypointPoint, count legacyInt32, axis int) {
	point := [2]float32{float32(pos.field_0), float32(pos.field_4)}
	mapgenWalkWallStrip(point, int32(count), axis, func(at [2]float32) {
		visit := mapgenWaypointPoint{field_0: mapgenDecorFloat(at[0]), field_4: mapgenDecorFloat(at[1])}
		removeMapgenWall(&visit)
	})
}

func lookupMapgenWall(pos *mapgenWaypointPoint, out *unsafe.Pointer) legacyInt32 {
	var fixed mapgenWorldPoint
	if !mapgenFixWorldCoords((*mapgenWorldPoint)(unsafe.Pointer(pos)), &fixed) || out == nil {
		return 0
	}
	x, y, valid := mapgenWallGridCell(fixed.x, fixed.y)
	if !valid {
		return 0
	}
	wall := GetServer().S().Walls.GetWallAtGrid(image.Pt(int(x), int(y)))
	if wall == nil {
		return 0
	}
	*out = unsafe.Pointer(wall)
	return 1
}

func removeMapgenWall(pos *mapgenWaypointPoint) legacyInt32 {
	var fixed mapgenWorldPoint
	if !mapgenFixWorldCoords((*mapgenWorldPoint)(unsafe.Pointer(pos)), &fixed) {
		return 0
	}
	x, y, valid := mapgenWallGridCell(fixed.x, fixed.y)
	if !valid {
		return 0
	}
	wall := GetServer().S().Walls.GetWallAtGrid(image.Pt(int(x), int(y)))
	if wall == nil {
		return 0
	}
	if data := wall.ServerAttachment; data != nil {
		secretWallRemoveNative4107A0(data)
		wall.SetData(nil)
	}
	GetServer().S().Walls.DeleteAtGrid(image.Pt(int(x), int(y)))
	return 1
}
func placeMapgenWall(position *mapgenDecorFloat) legacyInt32 {
	if memmap.Uint32(0x973F18, 35948) == 255 {
		return 1
	}
	var fixed mapgenWorldPoint
	if !mapgenFixWorldCoords((*mapgenWorldPoint)(unsafe.Pointer(position)), &fixed) {
		return 0
	}
	x, y, valid := mapgenWallGridCell(fixed.x, fixed.y)
	if !valid {
		return 0
	}
	grid := image.Pt(int(x), int(y))
	walls := &GetServer().S().Walls
	target := walls.GetWallAtGrid(grid)
	exists := target != nil
	if !exists {
		target = walls.CreateAtGrid(grid)
		if target == nil {
			return 0
		}
	}

	target.TileIndex = memmap.Uint8(0x973F18, 35948)
	direction := memmap.Uint8(0x973F18, 35952)
	if exists && mapArchive.mergeWalls == 1 {
		direction = WallMergeDirections(direction, target.Direction)
	}
	target.Direction = direction

	definition := walls.DefByInd(int(target.TileIndex))
	variation := memmap.Uint8(0x973F18, 35956)
	if mapArchive.repeatWalls != 0 {
		variation = 0
		if period := definition.VariationPeriod; period != 0 {
			variation = target.GridX % period
		}
	}
	if variation >= definition.Variations(int(direction), 0) {
		variation = 0
	}
	target.Variation = variation
	target.WallFlags = wall.Flag8
	return 1
}
func mapgenWallJunction(raw *mapgenDecorFloat) legacyInt32 {
	origin := *(*[2]mapgenDecorFloat)(unsafe.Pointer(raw))
	var mask legacyInt32
	for i, offset := range [...]struct {
		axis  int
		delta float64
	}{
		{1, -mapgenHallCellSize},
		{1, mapgenHallCellSize},
		{0, -mapgenHallCellSize},
		{0, mapgenHallCellSize},
	} {
		point := origin
		point[offset.axis] = mapgenDecorFloat(float64(point[offset.axis]) + offset.delta)
		var wall unsafe.Pointer
		if lookupMapgenWall((*mapgenWaypointPoint)(unsafe.Pointer(&point)), &wall) != 0 {
			mask |= 1 << i
		}
	}
	directions := [...]legacyInt32{-1, -1, -1, 1, -1, 10, 9, 6, -1, 7, 8, 4, 0, 3, 5, 2}
	if direction := directions[mask]; direction >= 0 {
		selectMapgenWallDirection(direction)
		return placeMapgenWall(raw)
	}
	return mask - 3
}
