package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func allocateMapgenMemory(count, elementSize uintptr) unsafe.Pointer {
	// Preserve native calloc'elementSize zero/overflow result before a diagnostic high
	// allocator converts count to Go int. Such allocations carry no high
	// pointer witness and use the shared nullable allocation.
	if count == 0 || elementSize == 0 || count > uintptr(^uint(0)>>1) || count > ^uintptr(0)/elementSize {
		return alloc.CallocC(count, elementSize)
	}
	return game4SupportAllocate(count, elementSize)
}

type mapgenGridStorage struct {
	table unsafe.Pointer
	mapgenGridView
}

var mapgenGrid mapgenGridStorage

func (grid mapgenGridStorage) release() {
	if grid.table == nil {
		return
	}
	for _, row := range grid.rows {
		game4SupportReleaseMemory(unsafe.Pointer(row))
	}
	forgetMapgenPointer(grid.table)
	game4SupportReleaseMemory(grid.table)
}

func allocateMapgenGrid_520EA0(theme *mapgenThemeBounds) bool {
	half := uint32(theme.gridHalf)
	side := 2*half + 1

	releaseMapgenGrid()
	legacyWords.mapgenGridSideSize_833A88 = legacyUint32(side)
	legacyWords.mapgenGridHalfSize_833A84 = legacyUint32(half)
	table := allocateMapgenMemory(uintptr(side), uintptr(unsafe.Sizeof((*mapgenGridCell)(nil))))
	if table == nil {
		return false
	}
	token := registerMapgenPointer(table)
	if token == 0 {
		game4SupportReleaseMemory(table)
		return false
	}
	legacyWords.mapgenGridTableToken_833A80 = legacyUint32(token)

	grid := mapgenGridStorage{table: table}
	grid.offset = int32(half)
	size := int32(side)
	if size > 0 {
		grid.rows = unsafe.Slice((**mapgenGridCell)(table), size)
	}
	// GAME.EXE publishes the table at 00520ED0, before allocating each row.
	mapgenGrid = grid
	for x := range grid.rows {
		row := allocateMapgenMemory(uintptr(size), uintptr(unsafe.Sizeof(mapgenGridCell{})))
		if row == nil {
			mapgenGrid = mapgenGridStorage{}
			grid.rows = grid.rows[:x]
			grid.release()
			legacyWords.mapgenGridTableToken_833A80 = 0
			return false
		}
		grid.rows[x] = (*mapgenGridCell)(row)
	}
	for x, row := range grid.rows {
		cells := unsafe.Slice(row, size)
		for y := range cells {
			cells[y].x = int32(x) - grid.offset
			cells[y].y = int32(y) - grid.offset
			cells[y].room = 0
		}
	}
	return true
}

func releaseMapgenGrid() {
	mapgenGrid.release()
	mapgenGrid = mapgenGridStorage{}
	legacyWords.mapgenGridTableToken_833A80 = 0
}

const mapgenBufferSize = 0x2000

var mapgenBuffer unsafe.Pointer

func mapgenAcquireBuffer(register func(unsafe.Pointer) uint32) (unsafe.Pointer, uint32) {
	buffer := allocateMapgenMemory(1, mapgenBufferSize)
	if buffer == nil {
		return nil, 0
	}
	token := register(buffer)
	if token == 0 {
		game4SupportReleaseMemory(buffer)
		return nil, 0
	}
	return buffer, token
}

func allocateMapgenBuffer() bool {
	freeMapgenBuffer()
	buffer, token := mapgenAcquireBuffer(func(ptr unsafe.Pointer) uint32 {
		return registerMapgenPointer(ptr)
	})
	mapgenBuffer = buffer
	legacyWords.mapgenScratchBufferToken_833A98 = legacyUint32(token)
	return buffer != nil
}

func freeMapgenBuffer() {
	if mapgenBuffer != nil {
		forgetMapgenPointer(mapgenBuffer)
		game4SupportReleaseMemory(mapgenBuffer)
		mapgenBuffer = nil
	}
	legacyWords.mapgenScratchBufferToken_833A98 = 0
}

func prepareMapgenWorkspace(theme *mapgenThemeBounds) bool {
	if !allocateMapgenBuffer() {
		releaseMapgenGrid()
		return false
	}
	if !allocateMapgenGrid_520EA0(theme) {
		freeMapgenBuffer()
		return false
	}
	return true
}
