package legacy

type mapgenTileEmissionAccess struct {
	fixCoordinates func(*mapgenWorldPoint, *mapgenWorldPoint) bool
	paint          func(*mapgenWorldPoint) int32
	rebuildWalls   func(*mapgenWorldPoint) bool
}

func (editor mapgenFloorEditor) emitTile(position *mapgenWorldPoint, access mapgenTileEmissionAccess) int32 {
	if position == nil {
		return 0
	}
	state := editor.brush
	if state.SelectedTile == emptyFloorPaintIndex {
		return 1
	}
	var fixed mapgenWorldPoint
	access.fixCoordinates(position, &fixed)
	if access.paint(&fixed) == 0 {
		return 0
	}
	// GAME.EXE 0051D61B reads the wall mode after painting the tile.
	if state.WallRebuildMode == 1 && !access.rebuildWalls(&fixed) {
		return 0
	}
	return 1
}

func placeMapgenTile_51D5E0(position *mapgenWorldPoint, rebuildWalls func(*mapgenWorldPoint) bool) int32 {
	return legacyMapgenFloorEditor(nil).emitTile(position, mapgenTileEmissionAccess{
		fixCoordinates: mapgenFixWorldCoords_4D3D90,
		paint:          paintMapgenTile,
		rebuildWalls:   rebuildWalls,
	})
}

func fillMapgenTileRectangle_5245A0(origin *mapgenWorldPoint, columns, rows int32, place func(*mapgenWorldPoint) uintptr) uintptr {
	if origin == nil {
		return 0
	}
	if columns <= 0 || rows <= 0 {
		return uintptr(int64(rows))
	}
	var result uintptr
	point := mapgenWorldPoint{y: addX87Float32MemoryAndStore(origin.y, mapgenCellSize/2)}
	for row := int32(0); row < rows; row++ {
		point.x = addX87Float32MemoryAndStore(origin.x, mapgenCellSize/2)
		for col := int32(0); col < columns; col++ {
			result = place(&point)
			point.x = addX87Float32MemoryAndStore(point.x, mapgenCellSize)
		}
		point.y = addX87Float32MemoryAndStore(point.y, mapgenCellSize)
	}
	return result
}

func fillMapgenTileColumn_524610(origin *mapgenWorldPoint, rows int32, place func(*mapgenWorldPoint) uintptr) uintptr {
	if origin == nil || rows <= 0 {
		return 0
	}
	point := mapgenWorldPoint{
		x: addX87Float32MemoryAndStore(origin.x, mapgenCellSize/2),
		y: addX87Float32MemoryAndStore(origin.y, mapgenCellSize/2),
	}
	var result uintptr
	for i := int32(0); i < rows; i++ {
		result = place(&point)
		point.y = addX87Float32MemoryAndStore(point.y, mapgenCellSize)
	}
	return result
}

func (editor mapgenFloorEditor) placeFillTile(position *mapgenWorldPoint) uintptr {
	return uintptr(editor.emitTile(position, mapgenTileEmissionAccess{
		fixCoordinates: mapgenFixWorldCoords_4D3D90,
		paint:          editor.paintTile,
		rebuildWalls: func(point *mapgenWorldPoint) bool {
			return rebuildMapgenWallsAt_527380(point, mapgenServerInWorld(editor.world), editor.wallTile)
		},
	}))
}
