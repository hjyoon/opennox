package legacy

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"
	"unsafe"
)

type mapgenGridOriginalAllocationProbe struct {
	Row   int
	First [3]int32
}

type mapgenGridOriginalAllocationEvent struct {
	Kind       string
	Size       uintptr
	Half, Side uint32
	Table      int
	Rows       []mapgenGridOriginalAllocationProbe
}

type mapgenGridOriginalAllocationCase struct {
	Name                 string
	Half, Side           uint32
	Failure              int
	Result               int32
	Table, AllocatedRows int
	Events               []mapgenGridOriginalAllocationEvent
	Coordinates          [][3]int32
}

func TestMapgenGridAllocationVisibilityAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00520EA0 exposes the row table to later allocator calls.
	data, err := os.ReadFile("testdata/mapgen_grid_allocation_visibility_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []mapgenGridOriginalAllocationCase
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 10 {
		t.Fatalf("original grid allocations=%d, want 10", len(samples))
	}
	InitBlobData()
	callbacks := 0
	for _, sample := range samples {
		callbacks += len(sample.Events)
		t.Run(sample.Name, func(t *testing.T) { testMapgenGridOriginalAllocation(t, sample) })
	}
	if callbacks != 43 {
		t.Errorf("original allocator calls=%d, want 43", callbacks)
	}
}

func testMapgenGridOriginalAllocation(t *testing.T, sample mapgenGridOriginalAllocationCase) {
	t.Helper()
	savedGrid := mapgenGrid
	savedAllocate, savedRelease := game4SupportAllocationService, game4SupportReleaseService
	savedTable, savedHalf, savedSide := legacyWords.mapgenGridTableToken_833A80, legacyWords.mapgenGridHalfSize_833A84, legacyWords.mapgenGridSideSize_833A88
	var table [7]*mapgenGridCell
	var cells [7][7]mapgenGridCell
	tablePointer := unsafe.Pointer(&table[0])
	t.Cleanup(func() {
		mapgenGrid = savedGrid
		game4SupportAllocationService, game4SupportReleaseService = savedAllocate, savedRelease
		legacyWords.mapgenGridTableToken_833A80, legacyWords.mapgenGridHalfSize_833A84, legacyWords.mapgenGridSideSize_833A88 = savedTable, savedHalf, savedSide
		forgetMapgenPointer(tablePointer)
	})
	mapgenGrid = mapgenGridStorage{}
	legacyWords.mapgenGridTableToken_833A80 = 0

	ids := map[unsafe.Pointer]int{tablePointer: 1}
	for index := range cells {
		ids[unsafe.Pointer(&cells[index][0])] = index + 2
	}
	var events []mapgenGridOriginalAllocationEvent
	var releases []int
	game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
		ordinal := len(events)
		if count != uintptr(sample.Side) {
			t.Fatalf("allocation %d count=%d, want %d", ordinal, count, sample.Side)
		}
		wantSize, nativeSize := unsafe.Sizeof(mapgenGridCell{}), uintptr(20)
		if ordinal == 0 {
			wantSize, nativeSize = unsafe.Sizeof(table[0]), 4
		}
		if size != wantSize {
			t.Fatalf("allocation %d element size=%d, want %d", ordinal, size, wantSize)
		}
		tableID := 0
		if mapgenGrid.table != nil {
			if mapgenGrid.table != tablePointer {
				t.Fatalf("unexpected grid table %p", mapgenGrid.table)
			}
			if token := uintptr(legacyWords.mapgenGridTableToken_833A80); resolveMapgenPointer(token) != tablePointer {
				t.Fatalf("grid table token %#x resolves to a different table", token)
			}
			tableID = 1
		}
		event := mapgenGridOriginalAllocationEvent{Kind: "alloc", Size: count * nativeSize,
			Half: uint32(legacyWords.mapgenGridHalfSize_833A84), Side: uint32(legacyWords.mapgenGridSideSize_833A88),
			Table: tableID, Rows: make([]mapgenGridOriginalAllocationProbe, 0, max(0, ordinal-1))}
		for row := 0; row < ordinal-1; row++ {
			cell := mapgenGridCellAt_520E60(int32(row)-int32(sample.Half), -int32(sample.Half))
			probe := mapgenGridOriginalAllocationProbe{Row: ids[unsafe.Pointer(cell)]}
			if cell != nil {
				probe.First = [3]int32{cell.x, cell.y, int32(cell.room)}
			}
			event.Rows = append(event.Rows, probe)
		}
		if ordinal > 0 && mapgenGridCellAt_520E60(int32(ordinal-1)-int32(sample.Half), -int32(sample.Half)) != nil {
			t.Fatal("lookup exposed a row before it was allocated")
		}
		events = append(events, event)
		if ordinal == sample.Failure {
			return nil
		}
		if ordinal == 0 {
			return tablePointer
		}
		return unsafe.Pointer(&cells[ordinal-1][0])
	}
	game4SupportReleaseService = func(pointer unsafe.Pointer) {
		if mapgenGrid.table != nil {
			t.Error("lookup still exposes the grid during failed allocation cleanup")
		}
		index, ok := ids[pointer]
		if !ok {
			t.Fatalf("released unexpected pointer %p", pointer)
		}
		releases = append(releases, index)
	}
	result := allocateMapgenGrid_520EA0(&mapgenThemeBounds{gridHalf: sample.Half})
	if result != (sample.Result != 0) {
		t.Fatalf("allocated=%t, want %t", result, sample.Result != 0)
	}
	if !reflect.DeepEqual(events, sample.Events) {
		t.Errorf("allocations=%+v, want %+v", events, sample.Events)
	}
	if result {
		if mapgenGrid.table != tablePointer || legacyWords.mapgenGridTableToken_833A80 == 0 {
			t.Error("completed grid was not published")
		}
		var coordinates [][3]int32
		half := int32(sample.Half)
		for x := -half; x <= half; x++ {
			for y := -half; y <= half; y++ {
				cell := mapgenGridCellAt_520E60(x, y)
				if cell == nil {
					t.Fatalf("missing grid cell (%d,%d)", x, y)
				}
				coordinates = append(coordinates, [3]int32{cell.x, cell.y, int32(cell.room)})
			}
		}
		if !slices.Equal(coordinates, sample.Coordinates) || len(releases) != 0 {
			t.Errorf("grid coordinates=%v releases=%v, want %v and no release", coordinates, releases, sample.Coordinates)
		}
		return
	}
	var wantReleases []int
	if sample.Table != 0 {
		for i := 0; i < sample.AllocatedRows; i++ {
			wantReleases = append(wantReleases, i+2)
		}
		wantReleases = append(wantReleases, 1)
	}
	if !slices.Equal(releases, wantReleases) || mapgenGrid.table != nil || legacyWords.mapgenGridTableToken_833A80 != 0 {
		t.Errorf("failed grid table=%p token=%#x releases=%v, want cleared table and releases=%v",
			mapgenGrid.table, legacyWords.mapgenGridTableToken_833A80, releases, wantReleases)
	}
}
