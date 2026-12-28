package legacy

import (
	"math"
	"unsafe"
)

const (
	mapgenCellSize         = 0x1.04371ep+5
	mapgenWorldToCellScale = 0x1.f7b4bap-6
)

func mapgenCellToWorld(cells int32) float32 {
	return storeFloat32TowardZero(mulFloat64TowardZero(float64(cells), mapgenCellSize))
}

func mapgenGridCoordinate(value float32) int64 {
	bias := 0.5
	if value < 0 {
		bias = -0.5
	}
	scaled := addFloat64TowardZero(float64(value)*mapgenWorldToCellScale, bias)
	if !(scaled >= -0x1p63 && scaled < 0x1p63) {
		return math.MinInt64
	}
	return int64(scaled)
}

func roundMapgenGridPoint_520DF0(position *mapgenWaypointPoint, grid *[2]legacyUint32) int64 {
	grid[0] = legacyUint32(mapgenGridCoordinate(float32(position.x)))
	// 00520E28 stores X before reading Y, including when the pairs overlap.
	y := mapgenGridCoordinate(float32(position.y))
	grid[1] = legacyUint32(y)
	return y
}

func mapgenRoomBoundBits(dimension, position legacyUint32) legacyUint32 {
	size := float32(mapgenRoomFloat(dimension))
	coord := float32(mapgenRoomFloat(position))
	return legacyUint32(math.Float32bits(addX87Float32MemoryAndStore(size, coord)))
}

type mapgenRoomGeometry struct {
	kind           legacyUint32
	grid           [2]legacyUint32
	cellDimensions [2]mapgenDimension
	position       [2]legacyUint32
	dimensions     [2]legacyUint32
	bounds         [4]legacyUint32
}

const (
	mapgenBoundMinX = iota
	mapgenBoundMinY
	mapgenBoundMaxX
	mapgenBoundMaxY
)

// GAME.EXE 00521940 and 00523E30 multiply signed cell counts by the same
// binary32 constant and store the world dimensions with x87 chop.
func setMapgenRoomWorldDimensions(room *mapgenRoomGeometry) {
	for axis, cells := range room.cellDimensions {
		room.dimensions[axis] = legacyUint32(math.Float32bits(mapgenCellToWorld(int32(cells))))
	}
}

func updateMapgenRoomBounds_521850(room *mapgenRoomGeometry) *mapgenRoomGeometry {
	maximumX := mapgenRoomBoundBits(room.dimensions[0], room.position[0])
	room.bounds[mapgenBoundMinX] = room.position[0]
	room.bounds[mapgenBoundMinY] = room.position[1]
	room.bounds[mapgenBoundMaxX] = maximumX
	room.bounds[mapgenBoundMaxY] = mapgenRoomBoundBits(room.dimensions[1], room.position[1])
	return room
}

type mapgenGridCell struct {
	pathDistance  uint16 // PE32 +0x00. GAME.EXE 0052106F stores the grid-path distance.
	pathVisit     uint8  // PE32 +0x02. GAME.EXE 0052106C stores the current search's visit marker.
	_             uint8
	x             int32
	y             int32
	pathQueueNext uint32 // PE32 +0x0C. GAME.EXE 0052158A links the search queue.
	room          uint32
}

// Remaining C callers use the original 20-byte cell and its PE32 room token.
var (
	_ [20]byte = [unsafe.Sizeof(mapgenGridCell{})]byte{}
	_ [0]byte  = [unsafe.Offsetof(mapgenGridCell{}.pathDistance)]byte{}
	_ [2]byte  = [unsafe.Offsetof(mapgenGridCell{}.pathVisit)]byte{}
	_ [4]byte  = [unsafe.Offsetof(mapgenGridCell{}.x)]byte{}
	_ [8]byte  = [unsafe.Offsetof(mapgenGridCell{}.y)]byte{}
	_ [12]byte = [unsafe.Offsetof(mapgenGridCell{}.pathQueueNext)]byte{}
	_ [16]byte = [unsafe.Offsetof(mapgenGridCell{}.room)]byte{}
)

type mapgenGridView struct {
	rows       []*mapgenGridCell
	rowLengths []int32
	offset     int32
}

func (grid mapgenGridView) at(x, y int32) *mapgenGridCell {
	x += grid.offset
	y += grid.offset
	side := int32(len(grid.rows))
	if x < 0 || y < 0 || x >= side || y >= side {
		return nil
	}
	row := grid.rows[x]
	if row == nil {
		return nil
	}
	if grid.rowLengths != nil && y >= grid.rowLengths[x] {
		return nil
	}
	return &unsafe.Slice(row, y+1)[y]
}

func mapgenGridCellAt_520E60(x, y int32) *mapgenGridCell {
	return legacyMapgenLayout.cellAt_520E60(x, y)
}

func (layout *mapgenLayout) cellAt_520E60(x, y int32) *mapgenGridCell {
	// GAME.EXE 00520E64–00520E89 read the active grid on each lookup.
	view := layout.grid.mapgenGridView
	if layout == &legacyMapgenLayout {
		view = layout.grid.activeView()
	}
	return view.at(x, y)
}

func mapgenWalkRoomCells(room *mapgenRoomGeometry, visit func(int32, int32) bool) {
	position := mapgenWaypointPoint{x: mapgenRoomFloat(room.position[0]), y: mapgenRoomFloat(room.position[1])}
	var gridOrigin [2]legacyUint32
	roundMapgenGridPoint_520DF0(&position, &gridOrigin)
	originX, originY := int32(gridOrigin[0]), int32(gridOrigin[1])
	for row := int32(0); row < int32(room.cellDimensions[1]); row++ {
		for column := int32(0); column < int32(room.cellDimensions[0]); column++ {
			if visit(originX+column, originY+row) {
				return
			}
		}
	}
}

func mapgenSetRoomCells(room *mapgenRoomGeometry, token uint32, at func(int32, int32) *mapgenGridCell) int32 {
	mapgenWalkRoomCells(room, func(x, y int32) bool {
		if cell := at(x, y); cell != nil {
			cell.room = token
		}
		return false
	})
	return int32(room.cellDimensions[1])
}

func mapgenFindRoomOccupant(room *mapgenRoomGeometry, at func(int32, int32) *mapgenGridCell) uint32 {
	var token uint32
	mapgenWalkRoomCells(room, func(x, y int32) bool {
		if cell := at(x, y); cell != nil {
			token = cell.room
		}
		return token != 0
	})
	return token
}

func findMapgenRoomAt_521200(room *mapgenRoomGeometry) *mapgenRoomRecord {
	return legacyMapgenLayout.findRoomAt_521200(room)
}

func (layout *mapgenLayout) findRoomAt_521200(room *mapgenRoomGeometry) *mapgenRoomRecord {
	token := mapgenFindRoomOccupant(room, layout.cellAt_520E60)
	if token == 0 {
		return nil
	}
	return mapgenRoomByToken(token)
}

func mapgenRoomWithinTheme(room *mapgenRoomGeometry, radius float32) bool {
	width, height := int32(room.cellDimensions[0]), int32(room.cellDimensions[1])
	startX := float64(math.Float32frombits(uint32(room.position[0])))
	y := float64(math.Float32frombits(uint32(room.position[1])))
	limit := float64(radius)
	for row := int32(0); row < height; row++ {
		x := startX
		for column := int32(0); column < width; column++ {
			if !(limit >= math.Abs(x) && limit >= math.Abs(y)) {
				return false
			}
			x = addFloat64TowardZero(x, mapgenCellSize)
		}
		y = addFloat64TowardZero(y, mapgenCellSize)
	}
	return true
}

func mapgenRoomFits(room *mapgenRoomGeometry, radius float32, at func(int32, int32) *mapgenGridCell) bool {
	return mapgenRoomWithinTheme(room, radius) && mapgenFindRoomOccupant(room, at) == 0
}

func setMapgenRoomPosition_521880(room *mapgenRoomGeometry, position *mapgenWaypointPoint) *mapgenRoomGeometry {
	room.position[0] = legacyUint32(math.Float32bits(float32(position.x)))
	room.position[1] = legacyUint32(math.Float32bits(float32(position.y)))
	// 00521899 passes the original position address after copying both words.
	roundMapgenGridPoint_520DF0(position, &room.grid)
	return updateMapgenRoomBounds_521850(room)
}
