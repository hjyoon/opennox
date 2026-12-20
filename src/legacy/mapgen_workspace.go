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

func (grid mapgenGridStorage) activeView() mapgenGridView {
	view := grid.mapgenGridView
	if grid.table == nil {
		return view
	}
	length := int32(legacyWords.mapgenGridSideSize_833A88)
	if length < 0 || int(length) > len(view.rows) {
		return mapgenGridView{}
	}
	view.rows = view.rows[:length]
	view.offset = int32(legacyWords.mapgenGridHalfSize_833A84)
	return view
}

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

func allocateMapgenGrid_520EA0(theme *mapgenThemeAlgorithm) (complete bool) {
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
	if capacity := int32(side); capacity > 0 {
		grid.rows = unsafe.Slice((**mapgenGridCell)(table), capacity)
		grid.rowLengths = make([]int32, capacity)
	}
	// GAME.EXE publishes the table at 00520ED0, before allocating each row.
	mapgenGrid = grid
	allocated := int32(0)
	defer func() {
		if complete {
			return
		}
		mapgenGrid = mapgenGridStorage{}
		grid.rows = grid.rows[:allocated]
		grid.release()
		legacyWords.mapgenGridTableToken_833A80 = 0
	}()
	// 00520EDC and 00520F0A read the side length between allocations.
	size := int32(legacyWords.mapgenGridSideSize_833A88)
	for allocated < size {
		if int(size) > len(grid.rows) {
			return false
		}
		row := allocateMapgenMemory(uintptr(size), uintptr(unsafe.Sizeof(mapgenGridCell{})))
		if row == nil {
			return false
		}
		grid.rows[allocated] = (*mapgenGridCell)(row)
		grid.rowLengths[allocated] = size
		allocated++
		size = int32(legacyWords.mapgenGridSideSize_833A88)
	}
	grid.rows, grid.rowLengths = grid.rows[:allocated], grid.rowLengths[:allocated]
	grid.offset = int32(legacyWords.mapgenGridHalfSize_833A84)
	if size > 0 {
		// A later allocator may have increased the side after a narrow row.
		for _, length := range grid.rowLengths[:size] {
			if length < size {
				return false
			}
		}
		for x, row := range grid.rows[:size] {
			cells := unsafe.Slice(row, size)
			for y := range cells {
				cells[y].x = int32(x) - grid.offset
				cells[y].y = int32(y) - grid.offset
				cells[y].room = 0
			}
		}
	}
	mapgenGrid = grid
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

func prepareMapgenWorkspace(theme *mapgenThemeAlgorithm) bool {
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
