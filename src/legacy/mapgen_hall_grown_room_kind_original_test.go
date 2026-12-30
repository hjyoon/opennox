package legacy

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"slices"
	"testing"
	"unsafe"
)

type mapgenHallGrownRoomGeometry struct {
	Cells [2]int32
	Point [2]uint32
	Grid  [2]int32
}

type mapgenHallGrownRoomAttempt struct {
	ParentKind uint32
	Allocated  bool
	Room       *mapgenHallGrownRoomGeometry
}

type mapgenHallGrownRoomCase struct {
	Name   string
	Parent struct {
		Kind          uint32
		Point, Extent [2]uint32
		Cells         [2]int32
	}
	AllocationKinds         []uint32
	Seed, Radius, FinalSeed uint32
	Accepted                bool
	Attempts                []mapgenHallGrownRoomAttempt
	Released, Published     []int
	ParentLinks             [4][]int
	NewRoomLinks            *[4][]int
}

func TestMapgenHallGrownRoomKindAgainstGameEXE(t *testing.T) {
	// 004D5682 reads the parent hall kind after allocating a room.
	// 004D571E reads it again after publishing, before linking both rooms.
	data, err := os.ReadFile("testdata/mapgen_hall_grown_room_kind_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []mapgenHallGrownRoomCase
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 11 {
		t.Fatalf("original room extensions=%d, want 11", len(samples))
	}
	InitBlobData()
	for _, sample := range samples {
		t.Run(sample.Name, func(t *testing.T) { testMapgenHallGrownRoomKind(t, sample) })
	}
}

func testMapgenHallGrownRoomKind(t *testing.T, sample mapgenHallGrownRoomCase) {
	t.Helper()
	isolateMapgenHallExpansionTest(t, mapgenThemeAlgorithm{
		midRoomSize:    6,
		radius:         math.Float32frombits(sample.Radius),
		recursionLimit: 1,
	}, sample.Seed)

	var parent mapgenRoomRecord
	parent.kind = legacyUint32(sample.Parent.Kind)
	for axis := range sample.Parent.Point {
		parent.position[axis] = legacyUint32(sample.Parent.Point[axis])
		parent.dimensions[axis] = legacyUint32(sample.Parent.Extent[axis])
		parent.cellDimensions[axis] = mapgenDimension(sample.Parent.Cells[axis])
	}
	rooms := make([]mapgenRoomRecord, len(sample.AllocationKinds))
	addresses := map[unsafe.Pointer]int{unsafe.Pointer(&parent): -1}
	t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(&parent)) })
	for i := range rooms {
		raw := unsafe.Pointer(&rooms[i])
		addresses[raw] = i + 1
		t.Cleanup(func() { forgetMapgenPointer(raw) })
	}
	var attempts []mapgenHallGrownRoomAttempt
	var released, published []int
	game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
		i := len(attempts)
		if count != 1 || size != mapgenRoomRecordSize || i >= len(rooms) {
			t.Fatalf("allocation %d requested count=%d size=%d", i, count, size)
		}
		kind := sample.AllocationKinds[i]
		if kind != 0 {
			parent.kind = legacyUint32(kind)
		}
		attempts = append(attempts, mapgenHallGrownRoomAttempt{ParentKind: uint32(parent.kind), Allocated: kind != 0})
		if kind == 0 {
			return nil
		}
		return unsafe.Pointer(&rooms[i])
	}
	capture := func(index int) *mapgenHallGrownRoomGeometry {
		room := &rooms[index-1]
		return &mapgenHallGrownRoomGeometry{
			Point: [2]uint32{uint32(room.position[0]), uint32(room.position[1])},
			Cells: [2]int32{int32(room.cellDimensions[0]), int32(room.cellDimensions[1])},
			Grid:  [2]int32{int32(room.grid[0]), int32(room.grid[1])},
		}
	}
	game4SupportReleaseService = func(raw unsafe.Pointer) {
		index := addresses[raw]
		if index <= 0 {
			t.Fatal("released a room outside the fixture")
		}
		attempts[index-1].Room = capture(index)
		released = append(released, index)
	}
	readLinks := func(room *mapgenRoomRecord, expected [4][]int) {
		for direction, row := range room.links {
			var got []int
			for _, token := range row[:room.counts[direction]] {
				got = append(got, addresses[resolveMapgenPointer(uintptr(token))])
			}
			if !slices.Equal(got, expected[direction]) {
				t.Errorf("room %d direction %d links=%v, want %v", addresses[unsafe.Pointer(room)], direction, got, expected[direction])
			}
		}
	}
	result := legacyMapgenLayout.expandHall_4D5630(&parent, 0, 0, 3, nil)
	if head := legacyMapgenLayout.rooms.head; head != nil {
		index := addresses[unsafe.Pointer(head)]
		if index <= 0 || head.listNext != 0 {
			t.Fatal("published an unexpected room list")
		}
		published = append(published, index)
		attempts[index-1].Room = capture(index)
		if sample.NewRoomLinks != nil {
			readLinks(&rooms[index-1], *sample.NewRoomLinks)
		}
	}
	readLinks(&parent, sample.ParentLinks)
	legacyCRTRand.Lock()
	finalSeed := legacyCRTRand.state
	legacyCRTRand.Unlock()
	if (result != 0) != sample.Accepted || finalSeed != sample.FinalSeed ||
		!slices.Equal(released, sample.Released) || !slices.Equal(published, sample.Published) {
		t.Errorf("accepted=%d seed=%08x released=%v published=%v, want %t, %08x, %v, %v",
			result, finalSeed, released, published, sample.Accepted, sample.FinalSeed, sample.Released, sample.Published)
	}
	if len(attempts) != len(sample.Attempts) {
		t.Errorf("allocation attempts=%d, want %d", len(attempts), len(sample.Attempts))
	}
	for i := 0; i < min(len(attempts), len(sample.Attempts)); i++ {
		if !reflect.DeepEqual(attempts[i], sample.Attempts[i]) {
			got, want := attempts[i], sample.Attempts[i]
			t.Errorf("attempt %d kind=%d allocated=%t room=%+v, want %d, %t, %+v",
				i+1, got.ParentKind, got.Allocated, got.Room, want.ParentKind, want.Allocated, want.Room)
		}
	}
}

func isolateMapgenHallExpansionTest(t *testing.T, themeValues mapgenThemeAlgorithm, seed uint32) {
	t.Helper()
	theme := activeMapgenThemeAlgorithm_74EB78()
	savedTheme := *theme
	*theme = themeValues
	savedRooms, savedGrid := legacyMapgenLayout.rooms, legacyMapgenLayout.grid
	savedHead := legacyWords.mapgenRoomListHeadToken_833A9C
	savedAllocate, savedRelease := game4SupportAllocationService, game4SupportReleaseService
	legacyMapgenLayout.rooms, legacyMapgenLayout.grid = mapgenRoomList{}, mapgenGridStorage{}
	legacyWords.mapgenRoomListHeadToken_833A9C = 0
	legacyCRTRand.Lock()
	savedSeed := legacyCRTRand.state
	legacyCRTRand.state = seed
	legacyCRTRand.Unlock()
	t.Cleanup(func() {
		*theme = savedTheme
		legacyMapgenLayout.rooms, legacyMapgenLayout.grid = savedRooms, savedGrid
		legacyWords.mapgenRoomListHeadToken_833A9C = savedHead
		game4SupportAllocationService, game4SupportReleaseService = savedAllocate, savedRelease
		legacyCRTRand.Lock()
		legacyCRTRand.state = savedSeed
		legacyCRTRand.Unlock()
	})
}
