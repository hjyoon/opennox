package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

type mapgenPrefabRoomCreationEvent struct {
	Room      uint32
	Kind      string
	Arguments [2]uint32
}

type mapgenPrefabRoomCreationSample struct {
	Name                               string
	Analyze, Allocate                  bool
	AllocatorChangesRoom, PriorRoom    bool
	Obstacle                           bool
	Radius, Width, Height, MarkerCount uint32
	Start                              [2]uint32
	Markers, FinalMarkers              [4][4]int32
	Events                             []mapgenPrefabRoomCreationEvent
	Result                             int32
	Room, Head, BlockerPrev, Cursor    uint32
	RoomWords                          [mapgenRoomRecordSize / 4]uint32
	Occupancy                          [][3]int32
}

func TestMapgenPrefabRoomCreationAgainstGameEXE(t *testing.T) {
	// Run the production 00526100 path against the original room records and grid.
	// The native NULL allocation cases stop at 0052616C, before using that pointer.
	data, err := os.ReadFile("testdata/mapgen_prefab_room_creation_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []mapgenPrefabRoomCreationSample
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 11 {
		t.Fatalf("original prefab room cases=%d, want 11", len(samples))
	}
	InitBlobData()
	total := 0
	for _, sample := range samples {
		total += len(sample.Events)
		t.Run(sample.Name, func(t *testing.T) { testMapgenPrefabRoomCreation(t, sample) })
	}
	if total != 22 {
		t.Errorf("original calls=%d, want 22", total)
	}
}

func testMapgenPrefabRoomCreation(t *testing.T, sample mapgenPrefabRoomCreationSample) {
	t.Helper()
	savedAnalyze, savedAllocate, savedRelease := mapgenPrefabAnalyzeEntry5262F0, game4SupportAllocationService, game4SupportReleaseService
	savedRooms, savedGrid, savedHead := mapgenRooms, mapgenGrid, legacyWords.mapgenRoomListHeadToken_833A9C
	cursor := memmap.PtrUint32(0x5D4594, mapgenPrefabStartCursorOffset_833ACC)
	firstOrder := memmap.PtrUint32(0x5D4594, mapgenPrefabStartOrderOffset_833AB8)
	positions := mapgenPrefabStartCells()
	savedCursor, savedOrder, savedX, savedY := *cursor, *firstOrder, *positions[0], *positions[1]
	*cursor, *firstOrder, *positions[0], *positions[1] = 0, 0, sample.Start[0], sample.Start[1]
	t.Cleanup(func() {
		mapgenPrefabAnalyzeEntry5262F0, game4SupportAllocationService, game4SupportReleaseService = savedAnalyze, savedAllocate, savedRelease
		mapgenRooms, mapgenGrid, legacyWords.mapgenRoomListHeadToken_833A9C = savedRooms, savedGrid, savedHead
		*cursor, *firstOrder, *positions[0], *positions[1] = savedCursor, savedOrder, savedX, savedY
	})

	room, old, blocker := &mapgenRankedRoom{}, &mapgenRankedRoom{}, &mapgenRankedRoom{}
	tokens := map[uint32]uint32{0: 0}
	for index, fixture := range [...]*mapgenRankedRoom{room, old, blocker} {
		token := mapgenRankedRoomToken(fixture)
		tokens[token] = uint32(index + 1)
		t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(fixture)) })
	}
	roomID := func(token uint32) uint32 {
		id, ok := tokens[token]
		if !ok {
			t.Fatalf("unknown room token %#x", token)
		}
		return id
	}

	prefab := mapgenThemePrefabRecord{
		width: math.Float32frombits(sample.Width), height: math.Float32frombits(sample.Height),
		maxMarkerCount: sample.MarkerCount,
	}
	if sample.PriorRoom {
		prefab.room = mapgenRankedRoomToken(old)
	}
	for index, marker := range sample.Markers {
		prefab.markers[index] = mapgenPrefabExit5262F0{
			mapgenPrefabIntPoint5262F0: mapgenPrefabIntPoint5262F0{x: marker[0], y: marker[1]},
			count:                      marker[2], present: marker[3],
		}
	}
	var theme mapgenThemeAlgorithm
	theme.radius = math.Float32frombits(sample.Radius)

	const half = 12
	var cells [2*half + 1][2*half + 1]mapgenGridCell
	var rows [2*half + 1]*mapgenGridCell
	for x := range rows {
		rows[x] = &cells[x][0]
		for y := range cells[x] {
			cells[x][y].x, cells[x][y].y = int32(x)-half, int32(y)-half
		}
	}
	mapgenGrid = mapgenGridStorage{mapgenGridView: mapgenGridView{rows: rows[:], offset: half}}
	mapgenRooms, legacyWords.mapgenRoomListHeadToken_833A9C = mapgenRoomList{}, 0
	if sample.Obstacle {
		mapgenInitRoomGeometry(&blocker.mapgenRoomGeometry, 3, 3)
		addMapgenListedRoom((*mapgenRoomListNode)(unsafe.Pointer(blocker)))
	}

	var events []mapgenPrefabRoomCreationEvent
	mapgenPrefabAnalyzeEntry5262F0 = func(themePointer *mapgenThemeAlgorithm, prefabPointer *mapgenThemePrefabRecord) bool {
		if themePointer != &theme || prefabPointer != &prefab {
			t.Fatal("prefab analysis received a different theme or prefab")
		}
		events = append(events, mapgenPrefabRoomCreationEvent{Kind: "analyze", Room: roomID(prefab.room)})
		return sample.Analyze
	}
	game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
		events = append(events, mapgenPrefabRoomCreationEvent{
			Kind: "allocate", Room: roomID(prefab.room), Arguments: [2]uint32{uint32(count), uint32(size)},
		})
		if sample.AllocatorChangesRoom {
			prefab.room = mapgenRankedRoomToken(blocker)
		}
		if !sample.Allocate {
			return nil
		}
		return unsafe.Pointer(room)
	}
	game4SupportReleaseService = func(pointer unsafe.Pointer) {
		if pointer != unsafe.Pointer(room) {
			t.Fatalf("unexpected released room %p", pointer)
		}
		events = append(events, mapgenPrefabRoomCreationEvent{Kind: "release", Room: roomID(prefab.room), Arguments: [2]uint32{1}})
	}

	result := makeMapgenPrefabRoom_526100(&theme, &prefab)
	if got := int32(result); got != sample.Result {
		t.Errorf("result=%d, want %d", got, sample.Result)
	}
	if !slices.Equal(events, sample.Events) {
		t.Errorf("calls=%+v, want %+v", events, sample.Events)
	}
	if id := roomID(prefab.room); id != sample.Room {
		t.Errorf("prefab room=%d, want %d", id, sample.Room)
	}
	head := uint32(legacyWords.mapgenRoomListHeadToken_833A9C)
	blockerNode := (*mapgenRoomListNode)(unsafe.Pointer(blocker))
	if roomID(head) != sample.Head || head != mapgenRooms.token || mapgenResolveListedRoom(head) != mapgenRooms.head ||
		roomID(blockerNode.prev) != sample.BlockerPrev || *cursor != sample.Cursor {
		t.Errorf("head=%d, blocker previous=%d, cursor=%d, want %d/%d/%d", roomID(head), roomID(blockerNode.prev), *cursor,
			sample.Head, sample.BlockerPrev, sample.Cursor)
	}
	words := *(*[mapgenRoomRecordSize / 4]uint32)(unsafe.Pointer(room))
	words[56/4], words[60/4] = roomID(words[56/4]), roomID(words[60/4])
	for i, word := range words {
		if word != sample.RoomWords[i] {
			t.Errorf("room offset %#x=%08x, want %08x", 4*i, word, sample.RoomWords[i])
		}
	}
	for index, marker := range prefab.markers {
		if got := [4]int32{marker.x, marker.y, marker.count, marker.present}; got != sample.FinalMarkers[index] {
			t.Errorf("marker %d=%v, want %v", index, got, sample.FinalMarkers[index])
		}
	}
	var occupancy [][3]int32
	for _, column := range cells {
		for _, cell := range column {
			if cell.room != 0 {
				occupancy = append(occupancy, [3]int32{cell.x, cell.y, int32(roomID(cell.room))})
			}
		}
	}
	if !slices.Equal(occupancy, sample.Occupancy) {
		t.Errorf("occupancy=%v, want %v", occupancy, sample.Occupancy)
	}
}
