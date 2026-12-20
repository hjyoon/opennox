package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

type mapgenOrdinaryHallStage struct {
	Name string
	Room int
}

type mapgenExpansionRoomSnapshot struct {
	Kind  uint32
	Point [2]uint32
	Grid  [2]int32
	Links [4][]int
}

type mapgenOrdinaryHallCase struct {
	Name                     string
	InitialDirection         int
	NewKind, Seed, FinalSeed uint32
	FailChild                bool
	RootPoint, RootExtent    [2]uint32
	Result                   int32
	Stages                   []mapgenOrdinaryHallStage
	Listed                   []int
	RootLinks                [4][]int
	Hall, Child              mapgenExpansionRoomSnapshot
}

func TestMapgenOrdinaryRoomHallKindAgainstGameEXE(t *testing.T) {
	// GAME.EXE 004D559D reads the new hall's live kind after expansion
	// succeeds, then appends the hall to that side of the starting room.
	data, err := os.ReadFile("testdata/mapgen_ordinary_room_hall_kind_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []mapgenOrdinaryHallCase
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 9 {
		t.Fatalf("original ordinary hall extensions=%d, want 9", len(samples))
	}
	InitBlobData()
	if !noxflags.HasEngine(noxflags.EngineNoRendering) {
		noxflags.SetEngine(noxflags.EngineNoRendering)
		t.Cleanup(func() { noxflags.UnsetEngine(noxflags.EngineNoRendering) })
	}
	for _, sample := range samples {
		t.Run(sample.Name, func(t *testing.T) { testMapgenOrdinaryRoomHallKind(t, sample) })
	}
}

func testMapgenOrdinaryRoomHallKind(t *testing.T, sample mapgenOrdinaryHallCase) {
	t.Helper()
	isolateMapgenHallExpansionTest(t, mapgenThemeAlgorithm{
		midHallLength:  6,
		midHallWidth:   3,
		hallLimit:      1,
		midRoomSize:    6,
		radius:         4096,
		recursionLimit: 3,
	}, sample.Seed)
	var root, blocker, hall, child mapgenRankedRoom
	root.kind, blocker.kind = 1, 1
	for axis := range sample.RootPoint {
		root.position[axis] = legacyUint32(sample.RootPoint[axis])
		root.dimensions[axis] = legacyUint32(sample.RootExtent[axis])
		root.cellDimensions[axis] = 10
	}
	blockerToken := mapgenRankedRoomToken(&blocker)
	for direction := range root.links {
		if direction != sample.InitialDirection {
			root.counts[direction] = 1
			root.links[direction][0] = blockerToken
		}
	}
	ids := map[unsafe.Pointer]int{
		unsafe.Pointer(&root): 1, unsafe.Pointer(&blocker): 2, unsafe.Pointer(&hall): 3, unsafe.Pointer(&child): 4,
	}
	for address := range ids {
		t.Cleanup(func() { forgetMapgenPointer(address) })
	}
	var wantCalls, calls []mapgenOrdinaryHallStage
	for _, entry := range sample.Stages {
		if entry.Name == "allocate" || entry.Name == "release" {
			wantCalls = append(wantCalls, entry)
		}
	}
	readList := func() []int {
		var list []int
		for room := mapgenRooms.head; room != nil; room = mapgenNextListedRoom(room, mapgenResolveListedRoom) {
			list = append(list, ids[unsafe.Pointer(room)])
		}
		return list
	}

	allocations := 0
	game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
		if count != 1 || size != mapgenRoomRecordSize || allocations >= 3 {
			t.Fatalf("allocation %d requested count=%d size=%d", allocations, count, size)
		}
		var ptr unsafe.Pointer
		switch allocations {
		case 0:
			ptr = unsafe.Pointer(&hall)
		case 1:
			if got := readList(); !slices.Equal(got, []int{3}) {
				t.Fatalf("list at child allocation=%v, want the published hall", got)
			}
			if !sample.FailChild {
				hall.kind = legacyUint32(sample.NewKind)
				ptr = unsafe.Pointer(&child)
			}
		case 2:
			if got := readList(); !slices.Equal(got, sample.Listed) {
				t.Errorf("list at the next attempt=%v, want %v", got, sample.Listed)
			}
		}
		allocations++
		calls = append(calls, mapgenOrdinaryHallStage{Name: "allocate", Room: ids[ptr]})
		return ptr
	}
	game4SupportReleaseService = func(raw unsafe.Pointer) {
		index := ids[raw]
		if slices.Contains(readList(), index) {
			t.Errorf("room %d was still listed when released", index)
		}
		calls = append(calls, mapgenOrdinaryHallStage{Name: "release", Room: index})
	}

	got := mapgenExpandOrdinaryRoom((*mapgenDecorByte)(unsafe.Pointer(&root)), 1, 0, 3, nil)
	if int32(got) != sample.Result || !slices.Equal(calls, wantCalls) || !slices.Equal(readList(), sample.Listed) {
		t.Errorf("expansion=%d allocation/release=%v list=%v, want %d, %v, %v",
			got, calls, readList(), sample.Result, wantCalls, sample.Listed)
	}
	legacyCRTRand.Lock()
	finalSeed := legacyCRTRand.state
	legacyCRTRand.Unlock()
	if finalSeed != sample.FinalSeed {
		t.Errorf("final random state=%08x, want %08x", finalSeed, sample.FinalSeed)
	}
	checkMapgenExpansionLinks(t, &root, sample.RootLinks, ids)
	checkMapgenExpansionRoom(t, &hall, sample.Hall, ids)
	checkMapgenExpansionRoom(t, &child, sample.Child, ids)
}

func checkMapgenExpansionLinks(t *testing.T, room *mapgenRankedRoom, want [4][]int, ids map[unsafe.Pointer]int) {
	t.Helper()
	for direction := range room.links {
		var got []int
		for _, token := range room.links[direction][:room.counts[direction]] {
			got = append(got, ids[resolveMapgenPointer(uintptr(token))])
		}
		if !slices.Equal(got, want[direction]) {
			t.Errorf("room %d side %d links=%v, want %v", ids[unsafe.Pointer(room)], direction, got, want[direction])
		}
	}
}

func checkMapgenExpansionRoom(t *testing.T, room *mapgenRankedRoom, want mapgenExpansionRoomSnapshot, ids map[unsafe.Pointer]int) {
	t.Helper()
	position := [2]uint32{uint32(room.position[0]), uint32(room.position[1])}
	grid := [2]int32{int32(room.grid[0]), int32(room.grid[1])}
	if uint32(room.kind) != want.Kind || position != want.Point || grid != want.Grid {
		t.Errorf("room %d kind=%d point=%08x grid=%v, want %d, %08x, %v",
			ids[unsafe.Pointer(room)], room.kind, position, grid, want.Kind, want.Point, want.Grid)
	}
	checkMapgenExpansionLinks(t, room, want.Links, ids)
}
