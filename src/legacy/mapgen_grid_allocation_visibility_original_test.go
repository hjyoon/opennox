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

type mapgenGridOriginalAllocationChange struct {
	At         int
	Half, Side *uint32
}

type mapgenGridOriginalAllocationCase struct {
	Name                 string
	Half, Side           uint32
	FinalHalf            *uint32
	Failure              int
	Result               int32
	Table, AllocatedRows int
	Changes              []mapgenGridOriginalAllocationChange
	Events               []mapgenGridOriginalAllocationEvent
	Coordinates          [][3]int32
}

func TestMapgenGridAllocationVisibilityAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00520EA0 exposes the row table to later allocator calls.
	testMapgenGridAllocationAgainstGameEXE(t, "mapgen_grid_allocation_visibility_original.json", 10, 43)
}

func TestMapgenGridAllocationRereadsDimensionsAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00520EA0 reads dimensions again after allocator callbacks.
	testMapgenGridAllocationAgainstGameEXE(t, "mapgen_grid_allocation_live_dimensions_original.json", 7, 38)
}

func testMapgenGridAllocationAgainstGameEXE(t *testing.T, name string, cases, calls int) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	var samples []mapgenGridOriginalAllocationCase
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != cases {
		t.Fatalf("original grid allocations=%d, want %d", len(samples), cases)
	}
	InitBlobData()
	callbacks := 0
	for _, sample := range samples {
		callbacks += len(sample.Events)
		t.Run(sample.Name, func(t *testing.T) { testMapgenGridOriginalAllocation(t, sample) })
	}
	if callbacks != calls {
		t.Errorf("original allocator calls=%d, want %d", callbacks, calls)
	}
}

func TestMapgenGridAllocationDiscardsInsufficientStorage(t *testing.T) {
	InitBlobData()
	t.Run("table-too-small", func(t *testing.T) {
		side := uint32(5)
		testMapgenGridOriginalAllocation(t, mapgenGridOriginalAllocationCase{
			Half: 1, Side: side, Table: 1, Failure: -1,
			Changes: []mapgenGridOriginalAllocationChange{{At: 0, Side: &side}},
			Events: []mapgenGridOriginalAllocationEvent{
				{Kind: "alloc", Size: 12, Half: 1, Side: 3, Rows: []mapgenGridOriginalAllocationProbe{}},
			},
		})
	})
	t.Run("earlier-row-too-short", func(t *testing.T) {
		narrow, full := uint32(1), uint32(3)
		testMapgenGridOriginalAllocation(t, mapgenGridOriginalAllocationCase{
			Half: 1, Side: full, Table: 1, AllocatedRows: 3, Failure: -1,
			Changes: []mapgenGridOriginalAllocationChange{{At: 0, Side: &narrow}, {At: 1, Side: &full}},
			Events: []mapgenGridOriginalAllocationEvent{
				{Kind: "alloc", Size: 12, Half: 1, Side: 3, Rows: []mapgenGridOriginalAllocationProbe{}},
				{Kind: "alloc", Size: 20, Half: 1, Side: 1, Table: 1, Rows: []mapgenGridOriginalAllocationProbe{}},
				{Kind: "alloc", Size: 60, Half: 1, Side: 3, Table: 1, Rows: []mapgenGridOriginalAllocationProbe{{Row: 2}}},
				{Kind: "alloc", Size: 60, Half: 1, Side: 3, Table: 1, Rows: []mapgenGridOriginalAllocationProbe{{Row: 2}, {Row: 3}}},
			},
		})
	})
}

func testMapgenGridOriginalAllocation(t *testing.T, sample mapgenGridOriginalAllocationCase) {
	t.Helper()
	savedGrid := legacyMapgenLayout.grid
	savedAllocate, savedRelease := game4SupportAllocationService, game4SupportReleaseService
	savedTable, savedHalf, savedSide := legacyWords.mapgenGridTableToken_833A80, legacyWords.mapgenGridHalfSize_833A84, legacyWords.mapgenGridSideSize_833A88
	var table [7]*mapgenGridCell
	var cells [7][7]mapgenGridCell
	tablePointer := unsafe.Pointer(&table[0])
	t.Cleanup(func() {
		legacyMapgenLayout.grid = savedGrid
		game4SupportAllocationService, game4SupportReleaseService = savedAllocate, savedRelease
		legacyWords.mapgenGridTableToken_833A80, legacyWords.mapgenGridHalfSize_833A84, legacyWords.mapgenGridSideSize_833A88 = savedTable, savedHalf, savedSide
		forgetMapgenPointer(tablePointer)
	})
	legacyMapgenLayout.grid = mapgenGridStorage{}
	legacyWords.mapgenGridTableToken_833A80 = 0

	ids := map[unsafe.Pointer]int{tablePointer: 1}
	for index := range cells {
		ids[unsafe.Pointer(&cells[index][0])] = index + 2
	}
	var events []mapgenGridOriginalAllocationEvent
	var releases []int
	game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
		ordinal := len(events)
		if ordinal >= len(sample.Events) {
			t.Fatalf("unexpected allocation %d (%d × %d bytes)", ordinal, count, size)
		}
		if want := uintptr(sample.Events[ordinal].Side); count != want {
			t.Fatalf("allocation %d count=%d, want %d", ordinal, count, want)
		}
		wantSize, nativeSize := unsafe.Sizeof(mapgenGridCell{}), uintptr(20)
		if ordinal == 0 {
			wantSize, nativeSize = unsafe.Sizeof(table[0]), 4
		}
		if size != wantSize {
			t.Fatalf("allocation %d element size=%d, want %d", ordinal, size, wantSize)
		}
		tableID := 0
		if legacyMapgenLayout.grid.table != nil {
			if legacyMapgenLayout.grid.table != tablePointer {
				t.Fatalf("unexpected grid table %p", legacyMapgenLayout.grid.table)
			}
			if token := uintptr(legacyWords.mapgenGridTableToken_833A80); resolveMapgenPointer(token) != tablePointer {
				t.Fatalf("grid table token %#x resolves to a different table", token)
			}
			tableID = 1
		}
		event := mapgenGridOriginalAllocationEvent{Kind: "alloc", Size: count * nativeSize,
			Half: uint32(legacyWords.mapgenGridHalfSize_833A84), Side: uint32(legacyWords.mapgenGridSideSize_833A88),
			Table: tableID, Rows: make([]mapgenGridOriginalAllocationProbe, 0, max(0, ordinal-1))}
		half := int32(event.Half)
		for row := 0; row < ordinal-1; row++ {
			cell := mapgenGridCellAt_520E60(int32(row)-half, -half)
			probe := mapgenGridOriginalAllocationProbe{Row: ids[unsafe.Pointer(cell)]}
			if cell != nil {
				probe.First = [3]int32{cell.x, cell.y, int32(cell.room)}
			}
			rowSize := int32(events[row+1].Size / 20)
			if rowSize < int32(count) && mapgenGridCellAt_520E60(int32(row)-half, rowSize-half) != nil {
				t.Error("lookup crossed the allocated row boundary")
			}
			event.Rows = append(event.Rows, probe)
		}
		if ordinal > 0 && mapgenGridCellAt_520E60(int32(ordinal-1)-half, -half) != nil {
			t.Fatal("lookup exposed a row before it was allocated")
		}
		events = append(events, event)
		for _, change := range sample.Changes {
			if change.At != ordinal {
				continue
			}
			if change.Half != nil {
				legacyWords.mapgenGridHalfSize_833A84 = legacyUint32(*change.Half)
			}
			if change.Side != nil {
				legacyWords.mapgenGridSideSize_833A88 = legacyUint32(*change.Side)
			}
		}
		if ordinal == sample.Failure {
			return nil
		}
		if ordinal == 0 {
			return tablePointer
		}
		return unsafe.Pointer(&cells[ordinal-1][0])
	}
	game4SupportReleaseService = func(pointer unsafe.Pointer) {
		if sample.Result == 0 && legacyMapgenLayout.grid.table != nil {
			t.Error("lookup still exposes the grid during failed allocation cleanup")
		}
		index, ok := ids[pointer]
		if !ok {
			t.Fatalf("released unexpected pointer %p", pointer)
		}
		releases = append(releases, index)
	}
	result := allocateMapgenGrid_520EA0(&mapgenThemeAlgorithm{gridHalf: sample.Half})
	if result != (sample.Result != 0) {
		t.Fatalf("allocated=%t, want %t", result, sample.Result != 0)
	}
	if !reflect.DeepEqual(events, sample.Events) {
		t.Errorf("allocations=%+v, want %+v", events, sample.Events)
	}
	if result {
		if legacyMapgenLayout.grid.table != tablePointer || legacyWords.mapgenGridTableToken_833A80 == 0 {
			t.Error("completed grid was not published")
		}
		var coordinates [][3]int32
		half := int32(sample.Half)
		if sample.FinalHalf != nil {
			half = int32(*sample.FinalHalf)
		}
		limit := int32(sample.Side) - half
		for x := -half; x < limit; x++ {
			for y := -half; y < limit; y++ {
				cell := mapgenGridCellAt_520E60(x, y)
				if cell == nil {
					t.Fatalf("missing grid cell (%d,%d)", x, y)
				}
				coordinates = append(coordinates, [3]int32{cell.x, cell.y, int32(cell.room)})
			}
		}
		if !slices.Equal(coordinates, sample.Coordinates) || len(releases) != 0 || len(legacyMapgenLayout.grid.activeView().rows) != int(sample.Side) {
			t.Errorf("grid side=%d coordinates=%v releases=%v, want side %d, %v and no release",
				len(legacyMapgenLayout.grid.activeView().rows), coordinates, releases, sample.Side, sample.Coordinates)
		}
		releaseMapgenGrid_520F80()
	}
	var wantReleases []int
	if sample.Table != 0 {
		rows := sample.AllocatedRows
		if result {
			rows = len(sample.Events) - 1
		}
		for i := 0; i < rows; i++ {
			wantReleases = append(wantReleases, i+2)
		}
		wantReleases = append(wantReleases, 1)
	}
	if !slices.Equal(releases, wantReleases) || legacyMapgenLayout.grid.table != nil || legacyWords.mapgenGridTableToken_833A80 != 0 {
		t.Errorf("released grid table=%p token=%#x releases=%v, want cleared table and releases=%v",
			legacyMapgenLayout.grid.table, legacyWords.mapgenGridTableToken_833A80, releases, wantReleases)
	}
}
