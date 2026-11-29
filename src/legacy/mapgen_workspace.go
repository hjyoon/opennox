package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func allocateMapgenMemory(c, s uintptr) unsafe.Pointer {
	// Preserve native calloc's zero/overflow result before a diagnostic high
	// allocator converts count to Go int. Such allocations carry no high
	// pointer witness and use the shared nullable allocation.
	if c == 0 || s == 0 || c > uintptr(^uint(0)>>1) || c > ^uintptr(0)/s {
		return alloc.CallocC(c, s)
	}
	return game4SupportAllocate(c, s)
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

func allocateMapgenGrid(theme *mapgenThemeBounds) bool {
	half := uint32(theme.gridHalf)
	side := 2*half + 1

	releaseMapgenGrid()
	legacyWords.dword_5d4594_2487536 = legacyUint32(half)
	legacyWords.dword_5d4594_2487540 = legacyUint32(side)
	table := allocateMapgenMemory(uintptr(side), uintptr(unsafe.Sizeof((*mapgenGridCell)(nil))))
	if table == nil {
		return false
	}
	token := registerMapgenPointer(table)
	if token == 0 {
		game4SupportReleaseMemory(table)
		return false
	}
	legacyWords.dword_5d4594_2487532 = legacyUint32(token)

	grid := mapgenGridStorage{table: table}
	grid.offset = int32(half)
	if size := int32(side); size > 0 {
		grid.rows = unsafe.Slice((**mapgenGridCell)(table), size)
		for x := range grid.rows {
			row := allocateMapgenMemory(uintptr(size), uintptr(unsafe.Sizeof(mapgenGridCell{})))
			if row == nil {
				grid.rows = grid.rows[:x]
				grid.release()
				legacyWords.dword_5d4594_2487532 = 0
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
	}
	mapgenGrid = grid
	return true
}

func releaseMapgenGrid() {
	mapgenGrid.release()
	mapgenGrid = mapgenGridStorage{}
	legacyWords.dword_5d4594_2487532 = 0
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
	legacyWords.dword_5d4594_2487556 = legacyUint32(token)
	return buffer != nil
}

func freeMapgenBuffer() {
	if mapgenBuffer != nil {
		forgetMapgenPointer(mapgenBuffer)
		game4SupportReleaseMemory(mapgenBuffer)
		mapgenBuffer = nil
	}
	legacyWords.dword_5d4594_2487556 = 0
}

func prepareMapgenWorkspace(theme *mapgenThemeBounds) bool {
	if !allocateMapgenBuffer() {
		releaseMapgenGrid()
		return false
	}
	if !allocateMapgenGrid(theme) {
		freeMapgenBuffer()
		return false
	}
	return true
}
