package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/server"
)

const (
	mapgenWallCoordinateScale = 0x1.642c86p-5
	mapgenNoWallTile          = 0xff
)

var _ [12]byte = [unsafe.Sizeof(server.MapgenWallBrush{})]byte{}

func mapgenWallBrush_97CB84() *server.MapgenWallBrush {
	return &mapgenWallBrushStateInWorld(nil).Brush
}

// SelectMapgenWallDefinition_526CA0 uses the last matching wall definition.
// GAME.EXE PE32 file offset 0x126CA0.
func SelectMapgenWallDefinition_526CA0(name string) int {
	return selectMapgenWallDefinitionInWorld_526CA0(name, nil)
}

func selectMapgenWallDefinitionInWorld_526CA0(name string, world *server.Server) int {
	brush := &mapgenWallBrushStateInWorld(world).Brush
	definitions := mapgenServerInWorld(world).Walls.Defs()
	found := false
	for index := range definitions {
		if equalMapgenResourceNames_407B00(definitions[index].Name(), name) {
			brush.TileIndex = uint32(index)
			found = true
		}
	}
	if equalMapgenResourceNames_407B00(name, "NONE") {
		brush.TileIndex = mapgenNoWallTile
		return 1
	}
	if found {
		return 1
	}
	brush.TileIndex = 0
	return 0
}

func setMapgenWallMergeMode_526C80(mode legacyInt32, world *server.Server) legacyInt32 {
	if mode != 0 && mode != 1 {
		return 0
	}
	mapgenWallBrushStateInWorld(world).MergeWalls = uint32(mode)
	return 1
}

func selectMapgenWallDirection_526D50(direction legacyInt32, world *server.Server) legacyInt32 {
	brush := &mapgenWallBrushStateInWorld(world).Brush
	if direction < 0 || direction >= 15 {
		brush.Direction = 0
		return 0
	}
	brush.Direction = uint32(direction)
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

func placeMapgenHorizontalWallStrip_524500(pos *mapgenWaypointPoint, count legacyInt32, world *server.Server) legacyInt32 {
	return mapgenPlaceWallStrip(pos, count, 0, world)
}

func placeMapgenVerticalWallStrip_524550(pos *mapgenWaypointPoint, count legacyInt32, world *server.Server) legacyInt32 {
	return mapgenPlaceWallStrip(pos, count, 1, world)
}

func mapgenPlaceWallStrip(pos *mapgenWaypointPoint, count legacyInt32, axis int, world *server.Server) legacyInt32 {
	point := [2]float32{float32(pos.x), float32(pos.y)}
	result := selectMapgenWallDirection_526D50(legacyInt32(axis), world)
	if axis == 0 {
		result = count
	}
	mapgenWalkWallStrip(point, int32(count), axis, func(at [2]float32) {
		point := mapgenWaypointPoint{x: mapgenDecorFloat(at[0]), y: mapgenDecorFloat(at[1])}
		result = placeMapgenWall_526E60(&point.x, world)
	})
	return result
}

func removeMapgenHorizontalWallStrip_525330(pos *mapgenWaypointPoint, count legacyInt32, world *server.Server) {
	mapgenRemoveWallStrip(pos, count, 0, world)
}

func removeMapgenVerticalWallStrip_525370(pos *mapgenWaypointPoint, count legacyInt32, world *server.Server) {
	mapgenRemoveWallStrip(pos, count, 1, world)
}

func mapgenRemoveWallStrip(pos *mapgenWaypointPoint, count legacyInt32, axis int, world *server.Server) {
	point := [2]float32{float32(pos.x), float32(pos.y)}
	mapgenWalkWallStrip(point, int32(count), axis, func(at [2]float32) {
		visit := mapgenWaypointPoint{x: mapgenDecorFloat(at[0]), y: mapgenDecorFloat(at[1])}
		removeMapgenWall_527030(&visit, world)
	})
}

func lookupMapgenWall_526DD0(pos *mapgenWaypointPoint, out *unsafe.Pointer, world *server.Server) legacyInt32 {
	var fixed mapgenWorldPoint
	if !mapgenFixWorldCoords_4D3D90((*mapgenWorldPoint)(unsafe.Pointer(pos)), &fixed) || out == nil {
		return 0
	}
	x, y, valid := mapgenWallGridCell(fixed.x, fixed.y)
	if !valid {
		return 0
	}
	wall := mapgenServerInWorld(world).Walls.GetWallAtGrid(image.Pt(int(x), int(y)))
	if wall == nil {
		return 0
	}
	*out = unsafe.Pointer(wall)
	return 1
}

func removeMapgenWall_527030(pos *mapgenWaypointPoint, world *server.Server) legacyInt32 {
	var fixed mapgenWorldPoint
	if !mapgenFixWorldCoords_4D3D90((*mapgenWorldPoint)(unsafe.Pointer(pos)), &fixed) {
		return 0
	}
	x, y, valid := mapgenWallGridCell(fixed.x, fixed.y)
	if !valid {
		return 0
	}
	grid := image.Pt(int(x), int(y))
	walls := &mapgenServerInWorld(world).Walls
	wall := walls.GetWallAtGrid(grid)
	if wall == nil {
		return 0
	}
	if data := wall.ServerAttachment; data != nil {
		if world == nil {
			secretWallRemoveNative4107A0(data)
		} else {
			walls.RemoveSecret_4107A0((*server.SecretWall)(data))
		}
		wall.SetData(nil)
	}
	mapgenServerInWorld(world).Walls.DeleteAtGrid(grid)
	return 1
}

// placeMapgenWall_526E60 places the current brush on an even grid cell.
// GAME.EXE PE32 file offset 0x126E60.
func placeMapgenWall_526E60(position *mapgenDecorFloat, world *server.Server) legacyInt32 {
	state := mapgenWallBrushStateInWorld(world)
	brush := &state.Brush
	if brush.TileIndex == mapgenNoWallTile {
		return 1
	}
	var fixed mapgenWorldPoint
	if !mapgenFixWorldCoords_4D3D90((*mapgenWorldPoint)(unsafe.Pointer(position)), &fixed) {
		return 0
	}
	x, y, valid := mapgenWallGridCell(fixed.x, fixed.y)
	if !valid {
		return 0
	}
	grid := image.Pt(int(x), int(y))
	walls := &mapgenServerInWorld(world).Walls
	target := walls.GetWallAtGrid(grid)
	tile := byte(brush.TileIndex)
	definition := walls.DefinitionSlot_410D40(int(tile))
	if definition == nil {
		return 0
	}
	exists := target != nil
	if !exists {
		target = walls.CreateAtGrid(grid)
		if target == nil {
			return 0
		}
	}

	target.TileIndex = tile
	direction := byte(brush.Direction)
	if exists && state.MergeWalls == 1 {
		direction = WallMergeDirections(direction, target.Direction)
	}
	target.Direction = direction

	var variation byte
	if state.RepeatWalls == 0 {
		variation = byte(brush.Variation)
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

func mapgenWallJunction_5253B0(source *mapgenWaypointPoint, world *server.Server) legacyInt32 {
	return mapgenDrawWallJunction(source, func(point *mapgenWaypointPoint) bool {
		var wall unsafe.Pointer
		return lookupMapgenWall_526DD0(point, &wall, world) != 0
	}, func(point *mapgenWaypointPoint, direction legacyInt32) legacyInt32 {
		selectMapgenWallDirection_526D50(direction, world)
		return placeMapgenWall_526E60(&point.x, world)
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
