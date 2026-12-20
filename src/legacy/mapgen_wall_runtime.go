package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	mapgenWallCoordinateScale    = 0x1.642c86p-5
	mapgenWallBrushOffset_97CB84 = 0x97CB84 - mapgenTileStateBase
	mapgenNoWallTile             = 0xff
)

// GAME.EXE 004D3A56 through 004D3A62 reset these three PE32 DWORDs.
type mapgenWallBrush struct {
	tileIndex uint32 // 0097CB84, read as a DWORD at 00526E60 and a byte at 00526F16.
	direction uint32 // 0097CB88, set at 00526D5D.
	variation uint32 // 0097CB8C, read at 00526F4C when repetition is off.
}

var _ [12]byte = [unsafe.Sizeof(mapgenWallBrush{})]byte{}

func mapgenWallBrush_97CB84() *mapgenWallBrush {
	return memmap.PtrT[mapgenWallBrush](mapgenTileStateBase, mapgenWallBrushOffset_97CB84)
}

// SelectMapgenWallDefinition_526CA0 uses the last matching wall definition.
// GAME.EXE PE32 file offset 0x125CA0.
func SelectMapgenWallDefinition_526CA0(name string) int {
	brush := mapgenWallBrush_97CB84()
	definitions := GetServer().S().Walls.Defs()
	found := false
	for index := range definitions {
		if equalMapgenResourceNames_407B00(definitions[index].Name(), name) {
			brush.tileIndex = uint32(index)
			found = true
		}
	}
	if equalMapgenResourceNames_407B00(name, "NONE") {
		brush.tileIndex = mapgenNoWallTile
		return 1
	}
	if found {
		return 1
	}
	brush.tileIndex = 0
	return 0
}

func setMapgenWallMergeMode(mode legacyInt32) legacyInt32 {
	if mode != 0 && mode != 1 {
		return 0
	}
	mapArchive.mergeWalls = uint32(mode)
	return 1
}

func selectMapgenWallDirection_526D50(direction legacyInt32) legacyInt32 {
	brush := mapgenWallBrush_97CB84()
	if direction < 0 || direction >= 15 {
		brush.direction = 0
		return 0
	}
	brush.direction = uint32(direction)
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
	point := [2]float32{float32(pos.x), float32(pos.y)}
	result := selectMapgenWallDirection_526D50(legacyInt32(axis))
	if axis == 0 {
		result = count
	}
	mapgenWalkWallStrip(point, int32(count), axis, func(at [2]float32) {
		point := mapgenWaypointPoint{x: mapgenDecorFloat(at[0]), y: mapgenDecorFloat(at[1])}
		result = placeMapgenWall_526E60(&point.x)
	})
	return result
}

func mapgenRemoveWallStrip(pos *mapgenWaypointPoint, count legacyInt32, axis int) {
	point := [2]float32{float32(pos.x), float32(pos.y)}
	mapgenWalkWallStrip(point, int32(count), axis, func(at [2]float32) {
		visit := mapgenWaypointPoint{x: mapgenDecorFloat(at[0]), y: mapgenDecorFloat(at[1])}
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

// placeMapgenWall_526E60 places the current brush on an even grid cell.
// GAME.EXE PE32 file offset 0x125E60.
func placeMapgenWall_526E60(position *mapgenDecorFloat) legacyInt32 {
	brush := mapgenWallBrush_97CB84()
	if brush.tileIndex == mapgenNoWallTile {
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

	target.TileIndex = byte(brush.tileIndex)
	direction := byte(brush.direction)
	if exists && mapArchive.mergeWalls == 1 {
		direction = WallMergeDirections(direction, target.Direction)
	}
	target.Direction = direction

	definition := walls.DefByInd(int(target.TileIndex))
	var variation byte
	if mapArchive.repeatWalls == 0 {
		variation = byte(brush.variation)
	} else if period := definition.VariationPeriod; period != 0 {
		column := byte(x) // 00526F3C uses the input grid column for a new wall.
		if exists {
			column = target.GridX // 00526FD5 reads the column already stored on the wall.
		}
		variation = column % period
	}
	target.Variation = variation
	if !exists {
		target.WallFlags = wall.Flag8 // 00526F62 sets flags before checking the variant count.
	}
	if target.Variation >= definition.Variations(int(direction), 0) {
		target.Variation = 0
	}
	if exists {
		target.WallFlags = wall.Flag8 // 00527016 sets flags after checking the variant count.
	}
	return 1
}
func mapgenWallJunction(raw *mapgenDecorFloat) legacyInt32 {
	return mapgenDrawWallJunction((*mapgenWaypointPoint)(unsafe.Pointer(raw)), func(point *mapgenWaypointPoint) bool {
		var wall unsafe.Pointer
		return lookupMapgenWall(point, &wall) != 0
	}, func(point *mapgenWaypointPoint, direction legacyInt32) legacyInt32 {
		selectMapgenWallDirection_526D50(direction)
		return placeMapgenWall_526E60(&point.x)
	})
}

func mapgenDrawWallJunction(source *mapgenWaypointPoint, exists func(*mapgenWaypointPoint) bool,
	place func(*mapgenWaypointPoint, legacyInt32) legacyInt32) legacyInt32 {
	const cellSize = float32(mapgenCellSize)
	var mask legacyInt32
	var neighbor mapgenWaypointPoint
	// GAME.EXE 005253B0 reloads the origin before each lookup.
	for i, offset := range [...]struct {
		vertical bool
		delta    float32
	}{
		{true, -cellSize},
		{true, cellSize},
		{false, -cellSize},
		{false, cellSize},
	} {
		neighbor = *source
		if offset.vertical {
			neighbor.y = mapgenDecorFloat(addX87Float32MemoryAndStore(float32(neighbor.y), offset.delta))
		} else {
			neighbor.x = mapgenDecorFloat(addX87Float32MemoryAndStore(float32(neighbor.x), offset.delta))
		}
		if exists(&neighbor) {
			mask |= 1 << i
		}
	}
	directions := [...]legacyInt32{-1, -1, -1, 1, -1, 10, 9, 6, -1, 7, 8, 4, 0, 3, 5, 2}
	if direction := directions[mask]; direction >= 0 {
		return place(source, direction)
	}
	return mask - 3
}
