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
	_    uint32
	x    int32
	y    int32
	_    uint32
	room uint32
}

// Remaining C callers use the original 20-byte cell and its PE32 room token.
var (
	_ [20]byte = [unsafe.Sizeof(mapgenGridCell{})]byte{}
	_ [4]byte  = [unsafe.Offsetof(mapgenGridCell{}.x)]byte{}
	_ [8]byte  = [unsafe.Offsetof(mapgenGridCell{}.y)]byte{}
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
	// GAME.EXE 00520E64–00520E89 read the active grid on each lookup.
	return mapgenGrid.activeView().at(x, y)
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

func findMapgenRoomAt_521200(room *mapgenRoomGeometry) *mapgenRankedRoom {
	token := mapgenFindRoomOccupant(room, mapgenGridCellAt_520E60)
	if token == 0 {
		return nil
	}
	return mapgenRankedRoomByToken(token)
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

type mapgenThemeBounds struct {
	_                 [12]byte
	midHallWidth      int32 // +0x0C
	hallWidthVariance int32 // +0x10
	_                 [44]byte
	radius            float32 // +0x40
	gridHalf          uint32  // +0x44
}

var (
	_ [0x0C]byte = [unsafe.Offsetof(mapgenThemeBounds{}.midHallWidth)]byte{}
	_ [0x10]byte = [unsafe.Offsetof(mapgenThemeBounds{}.hallWidthVariance)]byte{}
	_ [0x40]byte = [unsafe.Offsetof(mapgenThemeBounds{}.radius)]byte{}
	_ [0x44]byte = [unsafe.Offsetof(mapgenThemeBounds{}.gridHalf)]byte{}
	_ [0x48]byte = [unsafe.Sizeof(mapgenThemeBounds{})]byte{}
)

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
